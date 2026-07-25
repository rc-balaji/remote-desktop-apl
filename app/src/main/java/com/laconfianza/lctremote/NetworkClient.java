package com.laconfianza.lctremote;

import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.os.Handler;
import android.os.Looper;

import org.json.JSONObject;

import java.io.BufferedInputStream;
import java.io.BufferedOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.EOFException;
import java.io.InputStream;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;
import java.security.KeyFactory;
import java.security.KeyPair;
import java.security.KeyPairGenerator;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.security.interfaces.ECPublicKey;
import java.security.spec.ECGenParameterSpec;
import java.security.spec.ECPoint;
import java.security.spec.ECPublicKeySpec;
import java.math.BigInteger;
import java.util.Arrays;
import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.concurrent.atomic.AtomicLong;

import javax.crypto.Cipher;
import javax.crypto.KeyAgreement;
import javax.crypto.Mac;
import javax.crypto.spec.GCMParameterSpec;
import javax.crypto.spec.SecretKeySpec;

public final class NetworkClient {
    public interface Listener {
        void onStatus(String status);
        void onConnected(int width, int height, boolean control, boolean clipboard, boolean files, String version);
        void onFrame(Bitmap bitmap, int remoteWidth, int remoteHeight);
        void onHostCursor(int x, int y);
        void onCapabilities(boolean control, boolean clipboard, boolean files);
        void onClipboard(String text);
        void onLatency(long milliseconds);
        void onDisconnected(String reason);
    }

    public static final byte HELLO = 0x01;
    public static final byte SCREEN = 0x02;
    public static final byte POINTER = 0x03;
    public static final byte MOUSE = 0x04;
    public static final byte KEY = 0x05;
    public static final byte PING = 0x06;
    public static final byte PONG = 0x07;
    public static final byte CAPABILITIES = 0x08;
    public static final byte DISCONNECT = 0x09;
    public static final byte CLIPBOARD_SET = 0x0A;
    public static final byte CLIPBOARD_GET = 0x0B;
    public static final byte CLIPBOARD_VALUE = 0x0C;
    public static final byte FILE_START = 0x0D;
    public static final byte FILE_CHUNK = 0x0E;
    public static final byte FILE_END = 0x0F;
    public static final byte HOST_CURSOR = 0x10;
    public static final byte TEXT = 0x12;
    public static final byte QUALITY = 0x13;

    private final Listener listener;
    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private final ExecutorService ioExecutor = Executors.newCachedThreadPool();
    private final ArrayBlockingQueue<CompressedFrame> decoderQueue = new ArrayBlockingQueue<>(1);
    private final ArrayBlockingQueue<OutgoingFrame> controlQueue = new ArrayBlockingQueue<>(256);
    private final AtomicBoolean connected = new AtomicBoolean(false);
    private final AtomicLong lastPingNanos = new AtomicLong();
    private final Object sendLock = new Object();

    private Socket socket;
    private DataInputStream input;
    private DataOutputStream output;
    private SecretKeySpec aesKey;
    private byte[] sendPrefix;
    private byte[] receivePrefix;
    private long sendCounter;
    private long receiveCounter;
    private Thread readerThread;
    private Thread decoderThread;
    private Thread pingThread;
    private Thread controlThread;

    public NetworkClient(Listener listener) {
        this.listener = listener;
    }

    public boolean isConnected() {
        return connected.get();
    }

    public void connect(String address, String pin) {
        if (connected.get()) {
            return;
        }
        ioExecutor.execute(() -> {
            try {
                postStatus("Connecting securely…");
                HostPort hp = parseAddress(address);
                Socket newSocket = new Socket();
                newSocket.connect(new InetSocketAddress(hp.host, hp.port), 10_000);
                newSocket.setTcpNoDelay(true);
                newSocket.setKeepAlive(true);
                DataInputStream in = new DataInputStream(new BufferedInputStream(newSocket.getInputStream(), 256 * 1024));
                DataOutputStream out = new DataOutputStream(new BufferedOutputStream(newSocket.getOutputStream(), 256 * 1024));
                performHandshake(in, out, pin);
                socket = newSocket;
                input = in;
                output = out;
                connected.set(true);
                startThreads();
                postStatus("Authenticated. Waiting for host approval…");
            } catch (Exception e) {
                closeTransport();
                postDisconnected("Connection failed: " + safeMessage(e));
            }
        });
    }

    public void disconnect(String reason) {
        if (!connected.getAndSet(false)) {
            postDisconnected(reason);
            return;
        }
        closeTransport();
        postDisconnected(reason);
    }

    private void startThreads() {
        readerThread = new Thread(this::readLoop, "lct-mobile-reader");
        decoderThread = new Thread(this::decodeLoop, "lct-mobile-decoder");
        pingThread = new Thread(this::pingLoop, "lct-mobile-ping");
        controlThread = new Thread(this::controlLoop, "lct-mobile-control-sender");
        readerThread.start();
        decoderThread.start();
        pingThread.start();
        controlThread.start();
    }

    private void readLoop() {
        try {
            while (connected.get()) {
                Frame frame = readFrame();
                handleFrame(frame.type, frame.payload);
            }
        } catch (Exception e) {
            if (connected.getAndSet(false)) {
                closeTransport();
                postDisconnected("Session ended: " + safeMessage(e));
            }
        }
    }

    private void decodeLoop() {
        try {
            while (connected.get() || !decoderQueue.isEmpty()) {
                CompressedFrame frame = decoderQueue.take();
                Bitmap bitmap = BitmapFactory.decodeByteArray(frame.jpeg, 0, frame.jpeg.length);
                if (bitmap != null) {
                    mainHandler.post(() -> listener.onFrame(bitmap, frame.width, frame.height));
                }
            }
        } catch (InterruptedException ignored) {
            Thread.currentThread().interrupt();
        }
    }

    private void controlLoop() {
        try {
            while (connected.get()) {
                OutgoingFrame frame = controlQueue.take();
                sendFrame(frame.type, frame.payload);
            }
        } catch (InterruptedException ignored) {
            Thread.currentThread().interrupt();
        } catch (Exception e) {
            if (connected.getAndSet(false)) {
                closeTransport();
                postDisconnected("Control channel ended: " + safeMessage(e));
            }
        }
    }

    private void pingLoop() {
        while (connected.get()) {
            try {
                long now = System.nanoTime();
                lastPingNanos.set(now);
                sendFrame(PING, ByteBuffer.allocate(8).order(ByteOrder.BIG_ENDIAN).putLong(now).array());
                Thread.sleep(2_000);
            } catch (Exception e) {
                return;
            }
        }
    }

    private void handleFrame(byte type, byte[] payload) throws Exception {
        switch (type) {
            case HELLO: {
                JSONObject json = new JSONObject(new String(payload, StandardCharsets.UTF_8));
                int width = json.optInt("width");
                int height = json.optInt("height");
                boolean control = json.optBoolean("control");
                boolean clipboard = json.optBoolean("clipboard");
                boolean files = json.optBoolean("files");
                String version = json.optString("version", "Windows host");
                mainHandler.post(() -> listener.onConnected(width, height, control, clipboard, files, version));
                break;
            }
            case SCREEN: {
                if (payload.length < 9) return;
                ByteBuffer b = ByteBuffer.wrap(payload).order(ByteOrder.BIG_ENDIAN);
                int width = b.getInt();
                int height = b.getInt();
                byte[] jpeg = new byte[payload.length - 8];
                b.get(jpeg);
                CompressedFrame compressed = new CompressedFrame(width, height, jpeg);
                if (!decoderQueue.offer(compressed)) {
                    decoderQueue.poll();
                    decoderQueue.offer(compressed);
                }
                break;
            }
            case HOST_CURSOR: {
                if (payload.length != 8) return;
                ByteBuffer b = ByteBuffer.wrap(payload).order(ByteOrder.BIG_ENDIAN);
                int x = b.getInt();
                int y = b.getInt();
                mainHandler.post(() -> listener.onHostCursor(x, y));
                break;
            }
            case CAPABILITIES: {
                JSONObject json = new JSONObject(new String(payload, StandardCharsets.UTF_8));
                boolean control = json.optBoolean("control");
                boolean clipboard = json.optBoolean("clipboard");
                boolean files = json.optBoolean("files");
                mainHandler.post(() -> listener.onCapabilities(control, clipboard, files));
                break;
            }
            case CLIPBOARD_VALUE: {
                String text = new String(payload, StandardCharsets.UTF_8);
                mainHandler.post(() -> listener.onClipboard(text));
                break;
            }
            case PONG: {
                if (payload.length == 8) {
                    long sent = ByteBuffer.wrap(payload).order(ByteOrder.BIG_ENDIAN).getLong();
                    long ms = Math.max(0L, (System.nanoTime() - sent) / 1_000_000L);
                    mainHandler.post(() -> listener.onLatency(ms));
                }
                break;
            }
            case DISCONNECT: {
                String reason = new String(payload, StandardCharsets.UTF_8);
                connected.set(false);
                closeTransport();
                postDisconnected(reason.isEmpty() ? "Host disconnected" : reason);
                break;
            }
            default:
                break;
        }
    }

    public void sendPointer(int x, int y, int button, boolean down) {
        sendInput(POINTER, x, y, button, down, 0, 0);
    }

    public void sendMouse(int x, int y, int button, boolean down, int wheel) {
        sendInput(MOUSE, x, y, button, down, wheel, 0);
    }

    public void sendKey(int key, boolean down) {
        sendInput(KEY, 0, 0, 0, down, 0, key);
    }

    private void sendInput(byte type, int x, int y, int button, boolean down, int wheel, int key) {
        try {
            JSONObject json = new JSONObject();
            json.put("x", x);
            json.put("y", y);
            json.put("button", button);
            json.put("down", down);
            json.put("wheel", wheel);
            json.put("key", key);
            boolean critical = button != 0 || key != 0 || wheel != 0;
            enqueueControl(type, json.toString().getBytes(StandardCharsets.UTF_8), critical);
        } catch (Exception ignored) {
        }
    }

    private void enqueueControl(byte type, byte[] payload, boolean critical) {
        if (!connected.get()) return;
        OutgoingFrame frame = new OutgoingFrame(type, payload);
        if (controlQueue.offer(frame)) return;
        // Bound memory and latency. Movement updates are disposable; discrete
        // clicks and key transitions replace the oldest queued item rather than
        // blocking Android's UI thread.
        controlQueue.poll();
        controlQueue.offer(frame);
    }

    public void sendText(String text) {
        if (text == null || text.isEmpty()) return;
        enqueueControl(TEXT, text.getBytes(StandardCharsets.UTF_8), true);
    }

    public void setClipboard(String text) {
        ioExecutor.execute(() -> {
            try {
                sendFrame(CLIPBOARD_SET, text.getBytes(StandardCharsets.UTF_8));
            } catch (Exception ignored) {
            }
        });
    }

    public void requestClipboard() {
        ioExecutor.execute(() -> {
            try {
                sendFrame(CLIPBOARD_GET, new byte[0]);
            } catch (Exception ignored) {
            }
        });
    }

    public void setQuality(int quality) {
        int q = Math.max(0, Math.min(2, quality));
        ioExecutor.execute(() -> {
            try {
                sendFrame(QUALITY, new byte[]{(byte) q});
            } catch (Exception ignored) {
            }
        });
    }

    public void uploadFile(String name, long size, InputStream source, Runnable onComplete, java.util.function.Consumer<String> onError) {
        ioExecutor.execute(() -> {
            try (InputStream in = source) {
                JSONObject meta = new JSONObject();
                meta.put("name", name);
                meta.put("size", size);
                sendFrame(FILE_START, meta.toString().getBytes(StandardCharsets.UTF_8));
                byte[] buffer = new byte[64 * 1024];
                long sent = 0;
                int n;
                while ((n = in.read(buffer)) >= 0) {
                    if (n == 0) continue;
                    sendFrame(FILE_CHUNK, Arrays.copyOf(buffer, n));
                    sent += n;
                    if (size >= 0 && sent > size) throw new EOFException("File grew during upload");
                }
                sendFrame(FILE_END, new byte[0]);
                mainHandler.post(onComplete);
            } catch (Exception e) {
                mainHandler.post(() -> onError.accept(safeMessage(e)));
            }
        });
    }

    private void performHandshake(DataInputStream in, DataOutputStream out, String pin) throws Exception {
        byte[] header = new byte[103];
        in.readFully(header);
        byte[] magic = Arrays.copyOfRange(header, 0, 6);
        if (!Arrays.equals(magic, "LCTM1S".getBytes(StandardCharsets.US_ASCII))) {
            throw new SecurityException("The Windows host does not support the mobile protocol");
        }
        byte[] salt = Arrays.copyOfRange(header, 6, 22);
        byte[] serverNonce = Arrays.copyOfRange(header, 22, 38);
        byte[] serverPublicBytes = Arrays.copyOfRange(header, 38, 103);

        KeyPairGenerator generator = KeyPairGenerator.getInstance("EC");
        generator.initialize(new ECGenParameterSpec("secp256r1"), new SecureRandom());
        KeyPair clientPair = generator.generateKeyPair();
        ECPublicKey clientPublic = (ECPublicKey) clientPair.getPublic();
        byte[] clientPublicBytes = encodePublicKey(clientPublic);
        ECPublicKey serverPublic = decodePublicKey(serverPublicBytes, clientPublic);
        KeyAgreement agreement = KeyAgreement.getInstance("ECDH");
        agreement.init(clientPair.getPrivate());
        agreement.doPhase(serverPublic, true);
        byte[] shared = agreement.generateSecret();

        byte[] clientNonce = new byte[16];
        new SecureRandom().nextBytes(clientNonce);
        MessageDigest digest = MessageDigest.getInstance("SHA-256");
        digest.update(shared);
        digest.update(pin.getBytes(StandardCharsets.UTF_8));
        digest.update(salt);
        digest.update(serverNonce);
        digest.update(clientNonce);
        byte[] keyBytes = digest.digest();
        byte[] transcript = concat(serverPublicBytes, clientPublicBytes, serverNonce, clientNonce);
        byte[] clientMac = hmac(keyBytes, "client".getBytes(StandardCharsets.US_ASCII), transcript);
        out.write(clientPublicBytes);
        out.write(clientNonce);
        out.write(clientMac);
        out.flush();
        byte[] serverMac = new byte[32];
        in.readFully(serverMac);
        byte[] expectedServer = hmac(keyBytes, "server".getBytes(StandardCharsets.US_ASCII), transcript);
        if (!MessageDigest.isEqual(serverMac, expectedServer)) {
            throw new SecurityException("Host authentication failed");
        }
        aesKey = new SecretKeySpec(keyBytes, "AES");
        sendPrefix = Arrays.copyOf(sha256(concat(keyBytes, "mobile-host-send".getBytes(StandardCharsets.US_ASCII))), 4);
        receivePrefix = Arrays.copyOf(sha256(concat(keyBytes, "host-mobile-send".getBytes(StandardCharsets.US_ASCII))), 4);
        sendCounter = 0;
        receiveCounter = 0;
    }

    private static byte[] encodePublicKey(ECPublicKey key) {
        byte[] x = unsignedFixed(key.getW().getAffineX(), 32);
        byte[] y = unsignedFixed(key.getW().getAffineY(), 32);
        byte[] out = new byte[65];
        out[0] = 0x04;
        System.arraycopy(x, 0, out, 1, 32);
        System.arraycopy(y, 0, out, 33, 32);
        return out;
    }

    private static ECPublicKey decodePublicKey(byte[] encoded, ECPublicKey template) throws Exception {
        if (encoded.length != 65 || encoded[0] != 0x04) {
            throw new SecurityException("Invalid host public key");
        }
        BigInteger x = new BigInteger(1, Arrays.copyOfRange(encoded, 1, 33));
        BigInteger y = new BigInteger(1, Arrays.copyOfRange(encoded, 33, 65));
        ECPublicKeySpec spec = new ECPublicKeySpec(new ECPoint(x, y), template.getParams());
        return (ECPublicKey) KeyFactory.getInstance("EC").generatePublic(spec);
    }

    private static byte[] unsignedFixed(BigInteger value, int size) {
        byte[] raw = value.toByteArray();
        byte[] out = new byte[size];
        int src = Math.max(0, raw.length - size);
        int len = Math.min(size, raw.length);
        System.arraycopy(raw, src, out, size - len, len);
        return out;
    }

    private void sendFrame(byte type, byte[] payload) throws Exception {
        if (!connected.get() || output == null) return;
        synchronized (sendLock) {
            byte[] plain = new byte[1 + payload.length];
            plain[0] = type;
            System.arraycopy(payload, 0, plain, 1, payload.length);
            byte[] nonce = nonce(sendPrefix, sendCounter++);
            Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
            cipher.init(Cipher.ENCRYPT_MODE, aesKey, new GCMParameterSpec(128, nonce));
            byte[] encrypted = cipher.doFinal(plain);
            output.writeInt(encrypted.length);
            output.write(encrypted);
            output.flush();
        }
    }

    private Frame readFrame() throws Exception {
        int length = input.readInt();
        if (length <= 16 || length > 32 * 1024 * 1024) {
            throw new SecurityException("Invalid encrypted frame length");
        }
        byte[] encrypted = new byte[length];
        input.readFully(encrypted);
        byte[] nonce = nonce(receivePrefix, receiveCounter++);
        Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
        cipher.init(Cipher.DECRYPT_MODE, aesKey, new GCMParameterSpec(128, nonce));
        byte[] plain = cipher.doFinal(encrypted);
        if (plain.length < 1) throw new SecurityException("Empty encrypted frame");
        return new Frame(plain[0], Arrays.copyOfRange(plain, 1, plain.length));
    }

    private void closeTransport() {
        connected.set(false);
        if (readerThread != null) readerThread.interrupt();
        if (decoderThread != null) decoderThread.interrupt();
        if (pingThread != null) pingThread.interrupt();
        if (controlThread != null) controlThread.interrupt();
        decoderQueue.clear();
        controlQueue.clear();
        try {
            if (socket != null) socket.close();
        } catch (Exception ignored) {
        }
        socket = null;
        input = null;
        output = null;
    }

    private void postStatus(String status) {
        mainHandler.post(() -> listener.onStatus(status));
    }

    private void postDisconnected(String reason) {
        mainHandler.post(() -> listener.onDisconnected(reason));
    }

    private static HostPort parseAddress(String raw) {
        String value = raw == null ? "" : raw.trim();
        if (value.startsWith("tcp://")) value = value.substring(6);
        String host = value;
        int port = 45901;
        int colon = value.lastIndexOf(':');
        if (colon > 0 && value.indexOf(':') == colon) {
            host = value.substring(0, colon).trim();
            try {
                int supplied = Integer.parseInt(value.substring(colon + 1).trim());
                port = supplied == 45900 ? 45901 : supplied;
            } catch (NumberFormatException ignored) {
                port = 45901;
            }
        }
        if (host.isEmpty()) host = "127.0.0.1";
        return new HostPort(host, port);
    }

    private static byte[] nonce(byte[] prefix, long counter) {
        ByteBuffer b = ByteBuffer.allocate(12).order(ByteOrder.BIG_ENDIAN);
        b.put(prefix);
        b.putLong(counter);
        return b.array();
    }

    private static byte[] hmac(byte[] key, byte[]... parts) throws Exception {
        Mac mac = Mac.getInstance("HmacSHA256");
        mac.init(new SecretKeySpec(key, "HmacSHA256"));
        for (byte[] p : parts) mac.update(p);
        return mac.doFinal();
    }

    private static byte[] sha256(byte[] data) throws Exception {
        return MessageDigest.getInstance("SHA-256").digest(data);
    }

    private static byte[] concat(byte[]... parts) {
        int length = 0;
        for (byte[] part : parts) length += part.length;
        byte[] out = new byte[length];
        int offset = 0;
        for (byte[] part : parts) {
            System.arraycopy(part, 0, out, offset, part.length);
            offset += part.length;
        }
        return out;
    }

    private static String safeMessage(Exception e) {
        String m = e.getMessage();
        return m == null || m.trim().isEmpty() ? e.getClass().getSimpleName() : m;
    }

    private static final class HostPort {
        final String host;
        final int port;
        HostPort(String host, int port) { this.host = host; this.port = port; }
    }

    private static final class Frame {
        final byte type;
        final byte[] payload;
        Frame(byte type, byte[] payload) { this.type = type; this.payload = payload; }
    }

    private static final class OutgoingFrame {
        final byte type;
        final byte[] payload;
        OutgoingFrame(byte type, byte[] payload) { this.type = type; this.payload = payload; }
    }

    private static final class CompressedFrame {
        final int width;
        final int height;
        final byte[] jpeg;
        CompressedFrame(int width, int height, byte[] jpeg) {
            this.width = width; this.height = height; this.jpeg = jpeg;
        }
    }
}
