package com.laconfianza.lctremote;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.PixelFormat;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.media.Image;
import android.media.ImageReader;
import android.media.projection.MediaProjection;
import android.media.projection.MediaProjectionManager;
import android.os.Build;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.IBinder;
import android.util.DisplayMetrics;
import android.view.WindowManager;

import java.io.BufferedInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.Inet4Address;
import java.net.InetAddress;
import java.net.NetworkInterface;
import java.net.ServerSocket;
import java.net.Socket;
import java.net.URI;
import java.net.URLDecoder;
import java.net.URLEncoder;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.security.SecureRandom;
import java.util.Collections;
import java.util.Enumeration;
import java.util.HashMap;
import java.util.Map;
import java.util.Locale;
import java.util.UUID;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public final class MobileHostService extends Service {
    public static final String ACTION_START = "com.laconfianza.lctremote.START_HOST";
    public static final String EXTRA_RESULT_CODE = "resultCode";
    public static final String EXTRA_RESULT_DATA = "resultData";
    private static final int PORT = 45921;
    private static final int NOTIFICATION_ID = 45921;
    private static final String CHANNEL_ID = "lct_remote_host";
    private static final long PIN_LIFETIME_MS = 5 * 60 * 1000L;

    private static volatile MobileHostService current;
    private static volatile HostSnapshot currentSnapshot = HostSnapshot.stopped();
    private static volatile ApprovalRequest currentApproval;

    public static final class HostSnapshot {
        public final boolean running;
        public final boolean captureActive;
        public final String address;
        public final String pin;
        public final long pinExpiresAtSeconds;
        public final String pairUri;

        HostSnapshot(boolean running, boolean captureActive, String address, String pin, long pinExpiresAtSeconds, String pairUri) {
            this.running = running;
            this.captureActive = captureActive;
            this.address = address;
            this.pin = pin;
            this.pinExpiresAtSeconds = pinExpiresAtSeconds;
            this.pairUri = pairUri;
        }

        static HostSnapshot stopped() {
            return new HostSnapshot(false, false, "—", "—", 0, null);
        }
    }

    public static final class ApprovalRequest {
        public final String id;
        public final String name;
        public final String remoteAddress;
        final CountDownLatch latch = new CountDownLatch(1);
        volatile boolean approved;

        ApprovalRequest(String name, String remoteAddress) {
            this.id = UUID.randomUUID().toString();
            this.name = name;
            this.remoteAddress = remoteAddress;
        }
    }

    private static final class Session {
        final String token;
        final String name;
        volatile long lastActivity;

        Session(String token, String name) {
            this.token = token;
            this.name = name;
            this.lastActivity = System.currentTimeMillis();
        }
    }

    public static HostSnapshot snapshot() {
        return currentSnapshot;
    }

    public static ApprovalRequest pendingApproval() {
        return currentApproval;
    }

    public static void resolveApproval(String id, boolean approved) {
        ApprovalRequest request = currentApproval;
        if (request == null || !request.id.equals(id)) return;
        request.approved = approved;
        request.latch.countDown();
        currentApproval = null;
    }

    private final SecureRandom random = new SecureRandom();
    private final ConcurrentHashMap<String, Session> sessions = new ConcurrentHashMap<>();
    private final ExecutorService clientPool = Executors.newFixedThreadPool(6);
    private final AtomicBoolean running = new AtomicBoolean(false);
    private volatile byte[] latestFrame;
    private volatile long latestFrameTime;
    private volatile String pin;
    private volatile long pinExpiresAt;
    private volatile String address;
    private volatile String pairUri;
    private volatile int captureWidth;
    private volatile int captureHeight;
    private ServerSocket serverSocket;
    private Thread serverThread;
    private HandlerThread captureThread;
    private Handler captureHandler;
    private MediaProjection mediaProjection;
    private VirtualDisplay virtualDisplay;
    private ImageReader imageReader;

    @Override
    public void onCreate() {
        super.onCreate();
        current = this;
        createNotificationChannel();
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        if (intent == null || !ACTION_START.equals(intent.getAction())) return START_NOT_STICKY;
        startForeground(NOTIFICATION_ID, buildNotification("Starting secure Android Host…"));
        int resultCode = intent.getIntExtra(EXTRA_RESULT_CODE, ActivityResultCode.CANCELED);
        @SuppressWarnings("deprecation")
        Intent resultData = (Intent) intent.getParcelableExtra(EXTRA_RESULT_DATA);
        if (resultCode != ActivityResultCode.OK || resultData == null) {
            stopSelf();
            return START_NOT_STICKY;
        }
        if (running.compareAndSet(false, true)) {
            try {
                rotatePin();
                address = "http://" + findLanAddress() + ":" + PORT;
                updatePairUri();
                startProjection(resultCode, resultData);
                startServer();
                updateSnapshot();
                updateNotification("Ready to receive · " + address);
            } catch (Throwable error) {
                running.set(false);
                updateNotification("Android Host failed: " + error.getClass().getSimpleName());
                stopSelf();
            }
        }
        return START_NOT_STICKY;
    }

    private void startProjection(int resultCode, Intent resultData) {
        MediaProjectionManager manager = (MediaProjectionManager) getSystemService(Context.MEDIA_PROJECTION_SERVICE);
        if (manager == null) throw new IllegalStateException("MediaProjection service unavailable");
        mediaProjection = manager.getMediaProjection(resultCode, resultData);
        if (mediaProjection == null) throw new IllegalStateException("Screen-sharing permission was not granted");
        mediaProjection.registerCallback(new MediaProjection.Callback() {
            @Override public void onStop() { stopSelf(); }
        }, new Handler(getMainLooper()));

        DisplayMetrics metrics = new DisplayMetrics();
        WindowManager windowManager = (WindowManager) getSystemService(Context.WINDOW_SERVICE);
        if (windowManager == null) throw new IllegalStateException("Window service unavailable");
        @SuppressWarnings("deprecation")
        android.view.Display display = windowManager.getDefaultDisplay();
        @SuppressWarnings("deprecation")
        DisplayMetrics ignored = metrics;
        display.getRealMetrics(ignored);
        int sourceWidth = Math.max(1, metrics.widthPixels);
        int sourceHeight = Math.max(1, metrics.heightPixels);
        float scale = Math.min(1f, 1080f / sourceWidth);
        captureWidth = Math.max(360, Math.round(sourceWidth * scale));
        captureHeight = Math.max(360, Math.round(sourceHeight * scale));

        captureThread = new HandlerThread("LCT-Android-Capture");
        captureThread.start();
        captureHandler = new Handler(captureThread.getLooper());
        imageReader = ImageReader.newInstance(captureWidth, captureHeight, PixelFormat.RGBA_8888, 2);
        imageReader.setOnImageAvailableListener(this::onImageAvailable, captureHandler);
        virtualDisplay = mediaProjection.createVirtualDisplay(
            "LCT Remote Android Host",
            captureWidth,
            captureHeight,
            Math.max(160, metrics.densityDpi),
            DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR,
            imageReader.getSurface(),
            null,
            captureHandler
        );
    }

    private void onImageAvailable(ImageReader reader) {
        Image image = null;
        try {
            image = reader.acquireLatestImage();
            if (image == null) return;
            long now = System.currentTimeMillis();
            if (now - latestFrameTime < 120) return;
            Image.Plane plane = image.getPlanes()[0];
            ByteBuffer buffer = plane.getBuffer();
            int pixelStride = plane.getPixelStride();
            int rowStride = plane.getRowStride();
            int rowPadding = rowStride - pixelStride * captureWidth;
            int bufferWidth = captureWidth + rowPadding / Math.max(1, pixelStride);
            Bitmap full = Bitmap.createBitmap(bufferWidth, captureHeight, Bitmap.Config.ARGB_8888);
            full.copyPixelsFromBuffer(buffer);
            Bitmap cropped = Bitmap.createBitmap(full, 0, 0, captureWidth, captureHeight);
            ByteArrayOutputStream output = new ByteArrayOutputStream(180_000);
            cropped.compress(Bitmap.CompressFormat.JPEG, 68, output);
            latestFrame = output.toByteArray();
            latestFrameTime = now;
            cropped.recycle();
            if (cropped != full) full.recycle();
            updateSnapshot();
        } catch (Throwable ignored) {
        } finally {
            if (image != null) image.close();
        }
    }

    private void startServer() throws IOException {
        serverSocket = new ServerSocket(PORT);
        serverSocket.setReuseAddress(true);
        serverThread = new Thread(() -> {
            while (running.get()) {
                try {
                    Socket socket = serverSocket.accept();
                    clientPool.execute(() -> handleClient(socket));
                } catch (IOException error) {
                    if (running.get()) updateNotification("Network listener error");
                }
            }
        }, "LCT-Android-Host-HTTP");
        serverThread.start();
    }

    private void handleClient(Socket socket) {
        try (Socket client = socket) {
            client.setSoTimeout(10_000);
            BufferedInputStream input = new BufferedInputStream(client.getInputStream());
            OutputStream output = client.getOutputStream();
            String requestLine = readLine(input);
            if (requestLine == null || requestLine.isEmpty()) return;
            String[] parts = requestLine.split(" ");
            if (parts.length < 2) return;
            String method = parts[0];
            String rawTarget = parts[1];
            Map<String, String> headers = new HashMap<>();
            String line;
            while ((line = readLine(input)) != null && !line.isEmpty()) {
                int colon = line.indexOf(':');
                if (colon > 0) headers.put(line.substring(0, colon).trim().toLowerCase(Locale.US), line.substring(colon + 1).trim());
            }
            int contentLength = parseInt(headers.get("content-length"), 0);
            byte[] bodyBytes = readBytes(input, Math.max(0, Math.min(contentLength, 1_100_000)));
            String body = new String(bodyBytes, StandardCharsets.UTF_8);
            URI uri = URI.create(rawTarget);
            String path = uri.getPath();
            Map<String, String> query = parseQuery(uri.getRawQuery());

            if ("GET".equals(method) && "/".equals(path)) {
                writeText(output, 200, "text/html; charset=utf-8", controllerHtml());
                return;
            }
            if ("GET".equals(method) && "/api/hello".equals(path)) {
                rotatePinIfExpired();
                writeJson(output, 200, "{\"active\":true,\"device\":\"Android\",\"control\":" + AndroidControlService.isConnected() + "}");
                return;
            }
            if ("POST".equals(method) && "/api/connect".equals(path)) {
                handleConnect(output, body, client.getInetAddress().getHostAddress());
                return;
            }
            String token = query.get("token");
            Session session = authenticate(token);
            if (session == null) {
                writeText(output, 401, "text/plain; charset=utf-8", "session expired");
                return;
            }
            session.lastActivity = System.currentTimeMillis();
            if ("GET".equals(method) && "/api/status".equals(path)) {
                writeJson(output, 200, "{\"active\":true,\"control\":" + AndroidControlService.isConnected() + ",\"width\":" + captureWidth + ",\"height\":" + captureHeight + "}");
                return;
            }
            if ("GET".equals(method) && "/api/frame".equals(path)) {
                byte[] frame = latestFrame;
                if (frame == null) {
                    writeEmpty(output, 204);
                } else {
                    writeBytes(output, 200, "image/jpeg", frame);
                }
                return;
            }
            if ("POST".equals(method) && "/api/input".equals(path)) {
                boolean result = applyAndroidInput(body);
                writeJson(output, result ? 200 : 409, "{\"ok\":" + result + "}");
                return;
            }
            if ("POST".equals(method) && "/api/disconnect".equals(path)) {
                sessions.remove(token);
                writeJson(output, 200, "{\"ok\":true}");
                return;
            }
            writeText(output, 404, "text/plain; charset=utf-8", "not found");
        } catch (Throwable ignored) { }
    }

    private void handleConnect(OutputStream output, String body, String remoteAddress) throws IOException {
        rotatePinIfExpired();
        String suppliedPin = jsonString(body, "pin");
        String name = jsonString(body, "name");
        if (name == null || name.trim().isEmpty()) name = "Remote controller";
        if (!pin.equals(suppliedPin)) {
            writeText(output, 401, "text/plain; charset=utf-8", "incorrect or expired PIN");
            return;
        }
        if (sessions.size() >= 3) {
            writeText(output, 429, "text/plain; charset=utf-8", "session limit reached");
            return;
        }
        if (currentApproval != null) {
            writeText(output, 409, "text/plain; charset=utf-8", "another approval is pending");
            return;
        }
        ApprovalRequest request = new ApprovalRequest(name.substring(0, Math.min(60, name.length())), remoteAddress);
        currentApproval = request;
        boolean responded;
        try { responded = request.latch.await(45, TimeUnit.SECONDS); }
        catch (InterruptedException error) { Thread.currentThread().interrupt(); responded = false; }
        if (currentApproval == request) currentApproval = null;
        if (!responded || !request.approved) {
            writeText(output, 403, "text/plain; charset=utf-8", responded ? "host declined" : "approval timed out; keep LCT Remote open on the phone");
            return;
        }
        String token = randomToken();
        sessions.put(token, new Session(token, request.name));
        rotatePin();
        updatePairUri();
        updateSnapshot();
        writeJson(output, 200, "{\"token\":\"" + jsonEscape(token) + "\",\"control\":" + AndroidControlService.isConnected() + ",\"width\":" + captureWidth + ",\"height\":" + captureHeight + "}");
    }

    private boolean applyAndroidInput(String body) {
        if (!AndroidControlService.isConnected()) return false;
        String type = jsonString(body, "type");
        if (type == null) return false;
        switch (type) {
            case "tap":
                return AndroidControlService.tap((float) jsonDouble(body, "x", .5), (float) jsonDouble(body, "y", .5), captureWidth, captureHeight);
            case "swipe":
                return AndroidControlService.swipe(
                    (float) jsonDouble(body, "x1", .5),
                    (float) jsonDouble(body, "y1", .5),
                    (float) jsonDouble(body, "x2", .5),
                    (float) jsonDouble(body, "y2", .5),
                    (long) jsonDouble(body, "duration", 250),
                    captureWidth,
                    captureHeight
                );
            case "back": return AndroidControlService.globalBack();
            case "home": return AndroidControlService.globalHome();
            case "text": return AndroidControlService.appendText(jsonString(body, "text"));
            case "set_text": return AndroidControlService.setText(jsonString(body, "text"));
            case "backspace": return AndroidControlService.backspace();
            default: return false;
        }
    }

    private Session authenticate(String token) {
        if (token == null || token.isEmpty()) return null;
        Session session = sessions.get(token);
        if (session == null) return null;
        if (System.currentTimeMillis() - session.lastActivity > 60 * 60 * 1000L) {
            sessions.remove(token);
            return null;
        }
        return session;
    }

    private void rotatePinIfExpired() {
        if (System.currentTimeMillis() >= pinExpiresAt) {
            rotatePin();
            updatePairUri();
            updateSnapshot();
        }
    }

    private void rotatePin() {
        pin = String.format(Locale.US, "%08d", random.nextInt(100_000_000));
        pinExpiresAt = System.currentTimeMillis() + PIN_LIFETIME_MS;
    }

    private void updatePairUri() {
        try {
            String device = Build.MODEL == null ? "Android" : Build.MODEL.replaceAll("[^A-Za-z0-9._-]", "-");
            pairUri = "lctremote://pair?a=" + URLEncoder.encode(address, "UTF-8")
                + "&p=" + pin
                + "&d=" + URLEncoder.encode(device, "UTF-8")
                + "&e=" + (pinExpiresAt / 1000L)
                + "&target=android";
        } catch (Exception error) {
            pairUri = null;
        }
    }

    private void updateSnapshot() {
        currentSnapshot = new HostSnapshot(
            running.get(),
            latestFrame != null,
            address == null ? "—" : address,
            pin == null ? "—" : pin,
            pinExpiresAt / 1000L,
            pairUri
        );
    }

    private String findLanAddress() {
        try {
            Enumeration<NetworkInterface> interfaces = NetworkInterface.getNetworkInterfaces();
            for (NetworkInterface network : Collections.list(interfaces)) {
                if (!network.isUp() || network.isLoopback()) continue;
                for (InetAddress candidate : Collections.list(network.getInetAddresses())) {
                    if (candidate instanceof Inet4Address && !candidate.isLoopbackAddress() && candidate.isSiteLocalAddress()) {
                        return candidate.getHostAddress();
                    }
                }
            }
        } catch (Exception ignored) { }
        return "127.0.0.1";
    }

    private void createNotificationChannel() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return;
        NotificationChannel channel = new NotificationChannel(CHANNEL_ID, "LCT Remote Android Host", NotificationManager.IMPORTANCE_LOW);
        channel.setDescription("Visible while this phone is sharing its screen for an approved remote session.");
        NotificationManager manager = getSystemService(NotificationManager.class);
        if (manager != null) manager.createNotificationChannel(channel);
    }

    private Notification buildNotification(String text) {
        Notification.Builder builder = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
            ? new Notification.Builder(this, CHANNEL_ID)
            : new Notification.Builder(this);
        return builder
            .setSmallIcon(android.R.drawable.stat_sys_upload)
            .setContentTitle("LCT Remote Android Host")
            .setContentText(text)
            .setOngoing(true)
            .setCategory(Notification.CATEGORY_SERVICE)
            .build();
    }

    private void updateNotification(String text) {
        NotificationManager manager = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (manager != null) manager.notify(NOTIFICATION_ID, buildNotification(text));
    }

    @Override
    public void onDestroy() {
        running.set(false);
        currentSnapshot = HostSnapshot.stopped();
        currentApproval = null;
        sessions.clear();
        try { if (serverSocket != null) serverSocket.close(); } catch (IOException ignored) { }
        if (virtualDisplay != null) virtualDisplay.release();
        if (imageReader != null) imageReader.close();
        if (mediaProjection != null) mediaProjection.stop();
        if (captureThread != null) captureThread.quitSafely();
        clientPool.shutdownNow();
        current = null;
        super.onDestroy();
    }

    @Override public IBinder onBind(Intent intent) { return null; }

    private static String readLine(InputStream input) throws IOException {
        ByteArrayOutputStream out = new ByteArrayOutputStream(128);
        int previous = -1;
        while (true) {
            int value = input.read();
            if (value == -1) return out.size() == 0 ? null : out.toString(StandardCharsets.ISO_8859_1.name());
            if (previous == '\r' && value == '\n') {
                byte[] bytes = out.toByteArray();
                int length = Math.max(0, bytes.length - 1);
                return new String(bytes, 0, length, StandardCharsets.ISO_8859_1);
            }
            out.write(value);
            previous = value;
            if (out.size() > 8192) throw new IOException("HTTP line too long");
        }
    }

    private static byte[] readBytes(InputStream input, int count) throws IOException {
        byte[] data = new byte[count];
        int offset = 0;
        while (offset < count) {
            int read = input.read(data, offset, count - offset);
            if (read < 0) break;
            offset += read;
        }
        if (offset == count) return data;
        byte[] actual = new byte[offset];
        System.arraycopy(data, 0, actual, 0, offset);
        return actual;
    }

    private static Map<String, String> parseQuery(String raw) {
        Map<String, String> values = new HashMap<>();
        if (raw == null || raw.isEmpty()) return values;
        for (String pair : raw.split("&")) {
            int equals = pair.indexOf('=');
            String key = equals >= 0 ? pair.substring(0, equals) : pair;
            String value = equals >= 0 ? pair.substring(equals + 1) : "";
            try { values.put(URLDecoder.decode(key, "UTF-8"), URLDecoder.decode(value, "UTF-8")); }
            catch (Exception ignored) { }
        }
        return values;
    }

    private static int parseInt(String value, int fallback) {
        try { return Integer.parseInt(value); } catch (Exception ignored) { return fallback; }
    }

    private static String jsonString(String json, String key) {
        if (json == null) return null;
        Matcher matcher = Pattern.compile("\\\"" + Pattern.quote(key) + "\\\"\\s*:\\s*\\\"((?:\\\\.|[^\\\"])*)\\\"").matcher(json);
        if (!matcher.find()) return null;
        return matcher.group(1).replace("\\\"", "\"").replace("\\\\", "\\").replace("\\n", "\n");
    }

    private static double jsonDouble(String json, String key, double fallback) {
        if (json == null) return fallback;
        Matcher matcher = Pattern.compile("\\\"" + Pattern.quote(key) + "\\\"\\s*:\\s*(-?[0-9]+(?:\\.[0-9]+)?)").matcher(json);
        if (!matcher.find()) return fallback;
        try { return Double.parseDouble(matcher.group(1)); } catch (Exception ignored) { return fallback; }
    }

    private String randomToken() {
        byte[] bytes = new byte[24];
        random.nextBytes(bytes);
        StringBuilder builder = new StringBuilder(bytes.length * 2);
        for (byte value : bytes) builder.append(String.format(Locale.US, "%02x", value & 0xff));
        return builder.toString();
    }

    private static String jsonEscape(String value) {
        return value.replace("\\", "\\\\").replace("\"", "\\\"").replace("\n", "\\n");
    }

    private static void writeJson(OutputStream output, int status, String body) throws IOException {
        writeText(output, status, "application/json; charset=utf-8", body);
    }

    private static void writeText(OutputStream output, int status, String contentType, String body) throws IOException {
        writeBytes(output, status, contentType, body.getBytes(StandardCharsets.UTF_8));
    }

    private static void writeEmpty(OutputStream output, int status) throws IOException {
        String header = "HTTP/1.1 " + status + " " + statusText(status) + "\r\nContent-Length: 0\r\nCache-Control: no-store\r\nConnection: close\r\n\r\n";
        output.write(header.getBytes(StandardCharsets.ISO_8859_1));
        output.flush();
    }

    private static void writeBytes(OutputStream output, int status, String contentType, byte[] body) throws IOException {
        String header = "HTTP/1.1 " + status + " " + statusText(status) + "\r\n"
            + "Content-Type: " + contentType + "\r\n"
            + "Content-Length: " + body.length + "\r\n"
            + "Cache-Control: no-store, no-cache, must-revalidate\r\n"
            + "X-Content-Type-Options: nosniff\r\n"
            + "Connection: close\r\n\r\n";
        output.write(header.getBytes(StandardCharsets.ISO_8859_1));
        output.write(body);
        output.flush();
    }

    private static String statusText(int status) {
        switch (status) {
            case 200: return "OK";
            case 204: return "No Content";
            case 400: return "Bad Request";
            case 401: return "Unauthorized";
            case 403: return "Forbidden";
            case 404: return "Not Found";
            case 409: return "Conflict";
            case 429: return "Too Many Requests";
            default: return "Error";
        }
    }

    private String controllerHtml() {
        return """
<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no"><title>LCT Android Host</title><style>
*{box-sizing:border-box}body{margin:0;background:#080d17;color:#eef2ff;font-family:Inter,Segoe UI,Arial,sans-serif;min-height:100vh}.top{height:68px;border-bottom:1px solid #24304a;display:flex;align-items:center;padding:0 20px;gap:12px;background:#0e1626}.logo{width:38px;height:38px;border-radius:12px;background:#5c6cff;display:grid;place-items:center;font-weight:800}.top strong{font-size:14px}.top small{display:block;color:#8e9ab2;margin-top:2px}.status{margin-left:auto;color:#7ee0bc;font-size:12px}.connect{min-height:calc(100vh - 68px);display:grid;place-items:center;padding:24px}.card{width:min(520px,100%);background:#111a2b;border:1px solid #293650;border-radius:22px;padding:24px;box-shadow:0 28px 80px #0008}.card h1{font-size:27px;margin:8px 0}.card p{color:#9ca9c0;line-height:1.55}.field{display:grid;gap:7px;margin-top:16px}.field span{font-size:11px;color:#aeb9cf}.field input{height:54px;border:1px solid #33415d;background:#0b1220;color:#fff;border-radius:13px;padding:0 14px;font-size:16px}.button{width:100%;height:54px;border:0;border-radius:13px;background:#5c6cff;color:#fff;font-weight:800;font-size:14px;margin-top:16px;cursor:pointer}.error{color:#ff9da8;font-size:12px;margin-top:12px;min-height:18px}.session{height:calc(100vh - 68px);display:none;grid-template-rows:1fr auto}.viewer{min-height:0;display:grid;place-items:center;overflow:hidden;padding:12px;background:#050812}.viewer img{display:block;max-width:100%;max-height:100%;object-fit:contain;touch-action:none;user-select:none;-webkit-user-drag:none;border-radius:8px;box-shadow:0 10px 40px #0009}.tools{display:flex;gap:8px;flex-wrap:wrap;padding:10px;background:#0e1626;border-top:1px solid #24304a}.tools button{height:40px;border:1px solid #34425d;background:#172238;color:#eaf0ff;border-radius:10px;padding:0 14px;font-weight:700}.tools button.danger{margin-left:auto;color:#ffabb4}.hint{font-size:11px;color:#8e9ab2;align-self:center;margin-left:8px}@media(max-width:700px){.connect{align-items:start}.card{padding:18px}.session{height:calc(100dvh - 68px)}.tools{overflow-x:auto;flex-wrap:nowrap}.tools button{white-space:nowrap}.hint{display:none}}
</style></head><body><header class="top"><div class="logo">L</div><div><strong>LCT Remote · Android Host</strong><small>Visible phone approval required</small></div><span id="status" class="status">Not connected</span></header>
<main id="connect" class="connect"><section class="card"><small>ANDROID RECEIVER</small><h1>Request a phone session</h1><p>Enter the expiring PIN shown beside the QR on the Android phone. Keep LCT Remote open so the phone can show the final approval prompt.</p><label class="field"><span>Your device name</span><input id="name" value="Windows desktop" maxlength="60"></label><label class="field"><span>One-time PIN</span><input id="pin" inputmode="numeric" maxlength="8" placeholder="00000000"></label><button id="connectBtn" class="button">Request connection</button><div id="error" class="error"></div></section></main>
<section id="session" class="session"><div class="viewer"><img id="screen" alt="Android screen"></div><div class="tools"><button id="back">Back</button><button id="home">Home</button><button id="keyboard">Type text</button><button id="backspace">Backspace</button><span id="hint" class="hint">Click or drag directly on the phone screen.</span><button id="disconnect" class="danger">Disconnect</button></div></section>
<script>
const q=new URLSearchParams(location.search),$=s=>document.querySelector(s);let token='',frameTimer=null,down=null,lastUrl='';const pin=q.get('pairPin');if(pin)$('#pin').value=pin;$('#name').value=q.get('name')||'Windows desktop';async function req(path,opt={}){const r=await fetch(path,{cache:'no-store',...opt});if(!r.ok)throw new Error((await r.text()).trim()||r.statusText);return r.headers.get('content-type')?.includes('json')?r.json():r.blob()}
$('#connectBtn').onclick=async()=>{const b=$('#connectBtn');b.disabled=true;$('#error').textContent='Waiting for approval on the Android phone…';try{const data=await req('/api/connect',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({pin:$('#pin').value.trim(),name:$('#name').value.trim()})});token=data.token;$('#connect').style.display='none';$('#session').style.display='grid';$('#status').textContent=data.control?'Connected · control ready':'Connected · view only';frameLoop()}catch(e){$('#error').textContent=e.message}finally{b.disabled=false}};
async function frameLoop(){if(!token)return;try{const r=await fetch('/api/frame?token='+encodeURIComponent(token)+'&t='+Date.now(),{cache:'no-store'});if(r.status===200){const blob=await r.blob(),url=URL.createObjectURL(blob);$('#screen').src=url;if(lastUrl)URL.revokeObjectURL(lastUrl);lastUrl=url}}catch{}frameTimer=setTimeout(frameLoop,110)}
function point(e){const r=$('#screen').getBoundingClientRect();return{x:Math.max(0,Math.min(1,(e.clientX-r.left)/r.width)),y:Math.max(0,Math.min(1,(e.clientY-r.top)/r.height))}}
async function input(data){if(!token)return;try{await req('/api/input?token='+encodeURIComponent(token),{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)})}catch(e){$('#hint').textContent=e.message}}
$('#screen').onpointerdown=e=>{e.preventDefault();$('#screen').setPointerCapture(e.pointerId);down={...point(e),time:Date.now()}};$('#screen').onpointerup=e=>{e.preventDefault();if(!down)return;const end=point(e),dx=end.x-down.x,dy=end.y-down.y,d=Math.hypot(dx,dy);if(d<.012)input({type:'tap',x:end.x,y:end.y});else input({type:'swipe',x1:down.x,y1:down.y,x2:end.x,y2:end.y,duration:Math.max(100,Date.now()-down.time)});down=null};
$('#back').onclick=()=>input({type:'back'});$('#home').onclick=()=>input({type:'home'});$('#backspace').onclick=()=>input({type:'backspace'});$('#keyboard').onclick=()=>{const value=prompt('Text to insert into the focused Android field');if(value!==null)input({type:'text',text:value})};$('#disconnect').onclick=async()=>{try{await req('/api/disconnect?token='+encodeURIComponent(token),{method:'POST'})}catch{}token='';clearTimeout(frameTimer);location.reload()};if(q.get('autoPair')==='1'&&pin)setTimeout(()=>$('#connectBtn').click(),300);
</script></body></html>
""";
    }

    private static final class ActivityResultCode {
        static final int OK = -1;
        static final int CANCELED = 0;
    }
}
