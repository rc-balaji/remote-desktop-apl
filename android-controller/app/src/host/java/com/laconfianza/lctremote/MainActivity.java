package com.laconfianza.lctremote;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.graphics.Bitmap;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.media.projection.MediaProjectionManager;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.provider.Settings;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
import android.view.WindowManager;
import android.view.inputmethod.InputMethodManager;
import android.webkit.JavascriptInterface;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import com.google.zxing.BarcodeFormat;
import com.google.zxing.integration.android.IntentIntegrator;
import com.google.zxing.integration.android.IntentResult;
import com.journeyapps.barcodescanner.BarcodeEncoder;

import java.io.File;
import java.io.FileOutputStream;
import java.io.PrintWriter;
import java.io.StringWriter;
import java.util.Locale;

public final class MainActivity extends Activity {
    private static final int FILE_CHOOSER_REQUEST = 701;
    private static final int MEDIA_PROJECTION_REQUEST = 702;
    private static final int NOTIFICATION_PERMISSION_REQUEST = 703;
    private static final String PREFS = "lct_remote_v9";
    private static final String KEY_ADDRESS = "address";
    private static final String KEY_PIN = "pin";

    private final int background = Color.rgb(9, 13, 22);
    private final int surface = Color.rgb(17, 24, 39);
    private final int surfaceRaised = Color.rgb(22, 31, 49);
    private final int line = Color.rgb(43, 54, 76);
    private final int muted = Color.rgb(150, 162, 184);
    private final int brand = Color.rgb(92, 108, 255);
    private final int success = Color.rgb(45, 196, 142);

    private final Handler uiHandler = new Handler(Looper.getMainLooper());
    private WebView webView;
    private ProgressBar progressBar;
    private ValueCallback<Uri[]> fileChooserCallback;
    private EditText addressInput;
    private EditText pinInput;
    private SharedPreferences prefs;
    private ImageView hostQrImage;
    private TextView hostStatus;
    private TextView hostAddress;
    private TextView hostPin;
    private TextView hostHelp;
    private Button hostToggle;
    private String renderedPairUri = "";
    private String visibleApprovalId = "";
    private boolean projectionRequestPending;

    private final Runnable hostPoller = new Runnable() {
        @Override public void run() {
            try {
                updateHostCard();
                showPendingApproval();
            } catch (Throwable error) {
                writeCrashLog(error);
            }
            uiHandler.postDelayed(this, 700);
        }
    };

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        installCrashLogger();
        super.onCreate(savedInstanceState);
        try {
            prefs = getSharedPreferences(PREFS, MODE_PRIVATE);
            Window window = getWindow();
            window.setStatusBarColor(background);
            window.setNavigationBarColor(background);
            window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
            showHome();
            handlePairingIntent(getIntent());
            uiHandler.post(hostPoller);
        } catch (Throwable error) {
            writeCrashLog(error);
            showStartupFailure(error);
        }
    }

    private void installCrashLogger() {
        final Thread.UncaughtExceptionHandler previous = Thread.getDefaultUncaughtExceptionHandler();
        Thread.setDefaultUncaughtExceptionHandler((thread, error) -> {
            writeCrashLog(error);
            if (previous != null) previous.uncaughtException(thread, error);
        });
    }

    private void writeCrashLog(Throwable error) {
        try {
            StringWriter writer = new StringWriter();
            error.printStackTrace(new PrintWriter(writer));
            File file = new File(getFilesDir(), "last_crash.txt");
            try (FileOutputStream output = new FileOutputStream(file, false)) {
                output.write(writer.toString().getBytes(java.nio.charset.StandardCharsets.UTF_8));
            }
        } catch (Throwable ignored) { }
    }

    private void showStartupFailure(Throwable error) {
        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(background);
        LinearLayout content = new LinearLayout(this);
        content.setOrientation(LinearLayout.VERTICAL);
        content.setPadding(dp(24), dp(48), dp(24), dp(32));
        TextView title = text("LCT Remote could not start", 24, Color.WHITE, Typeface.BOLD);
        TextView message = text("A local crash report was saved. Reopen the app after updating, or share the report from App info.", 14, muted, Typeface.NORMAL);
        message.setPadding(0, dp(14), 0, dp(20));
        TextView detail = text(error.getClass().getSimpleName() + ": " + String.valueOf(error.getMessage()), 11, Color.rgb(255, 173, 173), Typeface.NORMAL);
        Button settingsButton = button("Open app settings", false);
        settingsButton.setOnClickListener(v -> openAppSettings());
        content.addView(title);
        content.addView(message);
        content.addView(detail);
        content.addView(settingsButton, marginTop(dp(24), ViewGroup.LayoutParams.MATCH_PARENT, dp(54)));
        root.addView(content, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        setContentView(root);
    }

    private int dp(int value) {
        return Math.round(value * getResources().getDisplayMetrics().density);
    }

    private GradientDrawable rounded(int color, float radiusDp) {
        GradientDrawable drawable = new GradientDrawable();
        drawable.setColor(color);
        drawable.setCornerRadius(dp(Math.round(radiusDp)));
        return drawable;
    }

    private GradientDrawable outlined(int color, int strokeColor, int strokeDp, float radiusDp) {
        GradientDrawable drawable = rounded(color, radiusDp);
        drawable.setStroke(dp(strokeDp), strokeColor);
        return drawable;
    }

    private TextView text(String value, float sp, int color, int style) {
        TextView view = new TextView(this);
        view.setText(value);
        view.setTextSize(sp);
        view.setTextColor(color);
        view.setTypeface(Typeface.create("sans", style));
        return view;
    }

    private Button button(String label, boolean primary) {
        Button view = new Button(this);
        view.setText(label);
        view.setAllCaps(false);
        view.setTextSize(14);
        view.setTypeface(Typeface.DEFAULT_BOLD);
        view.setTextColor(primary ? Color.WHITE : Color.rgb(204, 213, 255));
        view.setBackground(primary ? rounded(brand, 14) : outlined(surfaceRaised, line, 1, 14));
        view.setPadding(dp(14), 0, dp(14), 0);
        return view;
    }

    private LinearLayout.LayoutParams marginTop(int top, int width, int height) {
        LinearLayout.LayoutParams params = new LinearLayout.LayoutParams(width, height);
        params.topMargin = top;
        return params;
    }

    private LinearLayout card() {
        LinearLayout card = new LinearLayout(this);
        card.setOrientation(LinearLayout.VERTICAL);
        card.setPadding(dp(18), dp(18), dp(18), dp(18));
        card.setBackground(outlined(surface, line, 1, 20));
        return card;
    }

    private void showHome() {
        exitImmersive();
        destroyWebView();
        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(background);
        ScrollView scroll = new ScrollView(this);
        scroll.setFillViewport(true);
        scroll.setClipToPadding(false);
        int bottomSafe = navigationBarHeight() + dp(30);
        scroll.setPadding(0, 0, 0, bottomSafe);
        root.addView(scroll, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

        LinearLayout content = new LinearLayout(this);
        content.setOrientation(LinearLayout.VERTICAL);
        content.setPadding(dp(20), dp(26), dp(20), dp(36));
        scroll.addView(content, new ScrollView.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout top = new LinearLayout(this);
        top.setOrientation(LinearLayout.HORIZONTAL);
        top.setGravity(Gravity.CENTER_VERTICAL);
        TextView logo = text("L", 21, Color.WHITE, Typeface.BOLD);
        logo.setGravity(Gravity.CENTER);
        logo.setBackground(rounded(brand, 14));
        top.addView(logo, new LinearLayout.LayoutParams(dp(46), dp(46)));
        LinearLayout brandCopy = new LinearLayout(this);
        brandCopy.setOrientation(LinearLayout.VERTICAL);
        brandCopy.setPadding(dp(12), 0, 0, 0);
        brandCopy.addView(text("LCT Remote", 17, Color.WHITE, Typeface.BOLD));
        TextView edition = text("UNIVERSAL PAIRING", 9, Color.rgb(143, 161, 255), Typeface.BOLD);
        edition.setLetterSpacing(.12f);
        brandCopy.addView(edition);
        top.addView(brandCopy, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        TextView network = text("● LAN / VPN", 10, success, Typeface.BOLD);
        network.setPadding(dp(10), dp(8), dp(10), dp(8));
        network.setBackground(rounded(Color.rgb(17, 47, 43), 99));
        top.addView(network);
        content.addView(top);

        TextView title = text("Scan to connect.\nShow QR to receive.", 32, Color.WHITE, Typeface.BOLD);
        title.setLineSpacing(0, .95f);
        content.addView(title, marginTop(dp(32), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        TextView subtitle = text("The same app can control a Windows computer or share this Android screen. Every receiving flow uses an expiring PIN and visible consent.", 14, muted, Typeface.NORMAL);
        subtitle.setLineSpacing(dp(3), 1f);
        content.addView(subtitle, marginTop(dp(12), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        File previousCrash = new File(getFilesDir(), "last_crash.txt");
        if (previousCrash.exists()) {
            TextView crashBanner = text("Previous app crash was recorded locally. This build uses a crash-safe launcher; the file stays private on this phone.", 11, Color.rgb(255, 209, 126), Typeface.BOLD);
            crashBanner.setPadding(dp(14), dp(12), dp(14), dp(12));
            crashBanner.setBackground(outlined(Color.rgb(51, 39, 20), Color.rgb(100, 73, 31), 1, 14));
            content.addView(crashBanner, marginTop(dp(18), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        }

        content.addView(buildControlCard(), marginTop(dp(24), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        content.addView(buildHostCard(), marginTop(dp(18), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        TextView safety = text("Android Host requires the system screen-sharing prompt. Touch control additionally requires the LCT Remote interaction service to be enabled by you.", 11, muted, Typeface.NORMAL);
        safety.setGravity(Gravity.CENTER);
        safety.setPadding(dp(8), dp(22), dp(8), dp(10));
        content.addView(safety);
        setContentView(root);
    }

    private View buildControlCard() {
        LinearLayout card = card();
        TextView kicker = text("CONTROL ANOTHER DEVICE", 10, Color.rgb(143, 161, 255), Typeface.BOLD);
        kicker.setLetterSpacing(.1f);
        card.addView(kicker);
        card.addView(text("Scan its QR or enter the address", 20, Color.WHITE, Typeface.BOLD), marginTop(dp(6), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        TextView copy = text("Works with a Windows receiver and Android Host beta on the same trusted network.", 12, muted, Typeface.NORMAL);
        copy.setPadding(0, dp(7), 0, 0);
        card.addView(copy);

        Button scan = button("Scan receiver QR   ▦", true);
        scan.setOnClickListener(v -> scanPairingQr());
        card.addView(scan, marginTop(dp(18), ViewGroup.LayoutParams.MATCH_PARENT, dp(56)));

        TextView divider = text("OR CONNECT MANUALLY", 9, Color.rgb(104, 118, 145), Typeface.BOLD);
        divider.setGravity(Gravity.CENTER);
        divider.setLetterSpacing(.1f);
        card.addView(divider, marginTop(dp(17), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        addressInput = editField(prefs.getString(KEY_ADDRESS, "192.168.1.2:45911"), "Remote address");
        card.addView(addressInput, marginTop(dp(16), ViewGroup.LayoutParams.MATCH_PARENT, dp(58)));
        pinInput = editField(prefs.getString(KEY_PIN, ""), "One-time PIN (optional)");
        pinInput.setInputType(android.text.InputType.TYPE_CLASS_NUMBER);
        card.addView(pinInput, marginTop(dp(10), ViewGroup.LayoutParams.MATCH_PARENT, dp(58)));

        LinearLayout actions = new LinearLayout(this);
        actions.setOrientation(LinearLayout.HORIZONTAL);
        Button paste = button("Paste", false);
        paste.setOnClickListener(v -> pasteConnectionDetails());
        Button connect = button("Open controller  →", true);
        connect.setOnClickListener(v -> openController(addressInput.getText().toString(), pinInput.getText().toString()));
        actions.addView(paste, new LinearLayout.LayoutParams(0, dp(54), .32f));
        LinearLayout.LayoutParams connectParams = new LinearLayout.LayoutParams(0, dp(54), .68f);
        connectParams.leftMargin = dp(10);
        actions.addView(connect, connectParams);
        card.addView(actions, marginTop(dp(12), ViewGroup.LayoutParams.MATCH_PARENT, dp(54)));
        return card;
    }

    private View buildHostCard() {
        LinearLayout card = card();
        TextView kicker = text("SHARE THIS PHONE", 10, Color.rgb(143, 161, 255), Typeface.BOLD);
        kicker.setLetterSpacing(.1f);
        card.addView(kicker);
        card.addView(text("Generate a QR for a PC or phone", 20, Color.WHITE, Typeface.BOLD), marginTop(dp(6), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        TextView copy = text("Start Android Host, approve screen sharing, then let the other device scan this phone's expiring QR.", 12, muted, Typeface.NORMAL);
        copy.setPadding(0, dp(7), 0, 0);
        card.addView(copy);

        hostStatus = text("Host is stopped", 12, muted, Typeface.BOLD);
        hostStatus.setPadding(dp(12), dp(10), dp(12), dp(10));
        hostStatus.setBackground(rounded(surfaceRaised, 12));
        card.addView(hostStatus, marginTop(dp(16), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        hostQrImage = new ImageView(this);
        hostQrImage.setAdjustViewBounds(true);
        hostQrImage.setScaleType(ImageView.ScaleType.FIT_CENTER);
        hostQrImage.setBackground(rounded(Color.WHITE, 18));
        hostQrImage.setPadding(dp(10), dp(10), dp(10), dp(10));
        hostQrImage.setVisibility(View.GONE);
        card.addView(hostQrImage, marginTop(dp(14), ViewGroup.LayoutParams.MATCH_PARENT, dp(280)));

        hostAddress = text("Address: —", 12, Color.WHITE, Typeface.NORMAL);
        hostAddress.setTextIsSelectable(true);
        hostPin = text("PIN: —", 19, Color.WHITE, Typeface.BOLD);
        hostPin.setTextIsSelectable(true);
        hostHelp = text("Screen viewing needs MediaProjection consent. Control needs the interaction service.", 11, muted, Typeface.NORMAL);
        hostHelp.setLineSpacing(dp(2), 1f);
        card.addView(hostAddress, marginTop(dp(14), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        card.addView(hostPin, marginTop(dp(6), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        card.addView(hostHelp, marginTop(dp(7), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout actions = new LinearLayout(this);
        actions.setOrientation(LinearLayout.HORIZONTAL);
        Button accessibility = button("Interaction service", false);
        accessibility.setOnClickListener(v -> showAccessibilityDisclosure());
        hostToggle = button("Start Android Host", true);
        hostToggle.setOnClickListener(v -> toggleAndroidHost());
        actions.addView(accessibility, new LinearLayout.LayoutParams(0, dp(54), .45f));
        LinearLayout.LayoutParams hostParams = new LinearLayout.LayoutParams(0, dp(54), .55f);
        hostParams.leftMargin = dp(10);
        actions.addView(hostToggle, hostParams);
        card.addView(actions, marginTop(dp(14), ViewGroup.LayoutParams.MATCH_PARENT, dp(54)));

        Button copyPair = button("Copy this phone's pairing link", false);
        copyPair.setOnClickListener(v -> {
            MobileHostService.HostSnapshot snapshot = MobileHostService.snapshot();
            if (snapshot == null || !snapshot.running || snapshot.pairUri == null) {
                toast("Start Android Host first");
                return;
            }
            copyText(snapshot.pairUri, "Pairing link copied");
        });
        card.addView(copyPair, marginTop(dp(10), ViewGroup.LayoutParams.MATCH_PARENT, dp(52)));
        return card;
    }

    private EditText editField(String value, String hint) {
        EditText input = new EditText(this);
        input.setText(value);
        input.setHint(hint);
        input.setSingleLine(true);
        input.setTextSize(15);
        input.setTextColor(Color.WHITE);
        input.setHintTextColor(Color.rgb(94, 108, 134));
        input.setPadding(dp(15), 0, dp(15), 0);
        input.setBackground(outlined(Color.rgb(13, 20, 34), line, 1, 14));
        return input;
    }

    private int navigationBarHeight() {
        int id = getResources().getIdentifier("navigation_bar_height", "dimen", "android");
        return id > 0 ? getResources().getDimensionPixelSize(id) : 0;
    }

    private void updateHostCard() {
        if (hostStatus == null) return;
        MobileHostService.HostSnapshot snapshot = MobileHostService.snapshot();
        boolean running = snapshot != null && snapshot.running;
        hostToggle.setText(running ? "Stop Android Host" : "Start Android Host");
        hostToggle.setBackground(running ? outlined(Color.rgb(54, 23, 30), Color.rgb(120, 48, 64), 1, 14) : rounded(brand, 14));
        if (!running) {
            hostStatus.setText("Host is stopped");
            hostStatus.setTextColor(muted);
            hostAddress.setText("Address: —");
            hostPin.setText("PIN: —");
            hostQrImage.setVisibility(View.GONE);
            renderedPairUri = "";
            return;
        }
        hostStatus.setText(snapshot.captureActive ? "● Ready to receive" : "Starting screen capture…");
        hostStatus.setTextColor(snapshot.captureActive ? success : Color.rgb(255, 205, 112));
        hostAddress.setText("Address: " + snapshot.address);
        long remaining = Math.max(0, snapshot.pinExpiresAtSeconds - System.currentTimeMillis() / 1000L);
        hostPin.setText(String.format(Locale.US, "PIN: %s   ·   %d:%02d", snapshot.pin, remaining / 60, remaining % 60));
        hostHelp.setText(AndroidControlService.isConnected()
            ? "View and touch control are ready. Every connection still needs approval on this phone."
            : "View-only host is ready. Enable Interaction service for PC-to-phone taps, swipes, Back, Home, and text input.");
        if (snapshot.pairUri != null && !snapshot.pairUri.equals(renderedPairUri)) {
            renderedPairUri = snapshot.pairUri;
            try {
                BarcodeEncoder encoder = new BarcodeEncoder();
                Bitmap bitmap = encoder.encodeBitmap(snapshot.pairUri, BarcodeFormat.QR_CODE, 900, 900);
                hostQrImage.setImageBitmap(bitmap);
                hostQrImage.setVisibility(View.VISIBLE);
            } catch (Throwable error) {
                hostQrImage.setVisibility(View.GONE);
                writeCrashLog(error);
            }
        }
    }

    private void showPendingApproval() {
        MobileHostService.ApprovalRequest request = MobileHostService.pendingApproval();
        if (request == null || request.id.equals(visibleApprovalId) || isFinishing()) return;
        visibleApprovalId = request.id;
        new AlertDialog.Builder(this)
            .setTitle("Allow remote session?")
            .setMessage(request.name + " at " + request.remoteAddress + " wants to view this Android screen.\n\nTouch control is available only when the interaction service is enabled.")
            .setCancelable(false)
            .setNegativeButton("Decline", (dialog, which) -> {
                MobileHostService.resolveApproval(request.id, false);
                visibleApprovalId = "";
            })
            .setPositiveButton("Allow", (dialog, which) -> {
                MobileHostService.resolveApproval(request.id, true);
                visibleApprovalId = "";
            })
            .show();
    }

    private void toggleAndroidHost() {
        MobileHostService.HostSnapshot snapshot = MobileHostService.snapshot();
        if (snapshot != null && snapshot.running) {
            stopService(new Intent(this, MobileHostService.class));
            toast("Android Host stopped");
            return;
        }
        if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            projectionRequestPending = true;
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, NOTIFICATION_PERMISSION_REQUEST);
            return;
        }
        requestScreenCapture();
    }

    private void requestScreenCapture() {
        try {
            MediaProjectionManager manager = (MediaProjectionManager) getSystemService(Context.MEDIA_PROJECTION_SERVICE);
            if (manager == null) throw new IllegalStateException("Screen sharing is not available on this phone");
            startActivityForResult(manager.createScreenCaptureIntent(), MEDIA_PROJECTION_REQUEST);
        } catch (Throwable error) {
            writeCrashLog(error);
            toast(error.getMessage() == null ? "Unable to request screen sharing" : error.getMessage());
        }
    }

    private void startHostService(int resultCode, Intent data) {
        Intent service = new Intent(this, MobileHostService.class);
        service.setAction(MobileHostService.ACTION_START);
        service.putExtra(MobileHostService.EXTRA_RESULT_CODE, resultCode);
        service.putExtra(MobileHostService.EXTRA_RESULT_DATA, data);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) startForegroundService(service); else startService(service);
        toast("Starting Android Host…");
    }

    private void scanPairingQr() {
        try {
            IntentIntegrator integrator = new IntentIntegrator(this);
            integrator.setDesiredBarcodeFormats(BarcodeFormat.QR_CODE.name());
            integrator.setPrompt("Scan the QR shown by the receiving device");
            integrator.setBeepEnabled(false);
            integrator.setOrientationLocked(false);
            integrator.setBarcodeImageEnabled(false);
            integrator.initiateScan();
        } catch (Throwable error) {
            writeCrashLog(error);
            toast("QR scanner could not start");
        }
    }

    private void handlePairingIntent(Intent intent) {
        if (intent == null || intent.getData() == null) return;
        Uri uri = intent.getData();
        if ("lctremote".equalsIgnoreCase(uri.getScheme()) && "pair".equalsIgnoreCase(uri.getHost())) {
            confirmPairingUri(uri.toString());
        }
    }

    private void confirmPairingUri(String raw) {
        try {
            Uri uri = Uri.parse(raw);
            if (!"lctremote".equalsIgnoreCase(uri.getScheme()) || !"pair".equalsIgnoreCase(uri.getHost())) {
                throw new IllegalArgumentException("This is not an LCT Remote pairing QR");
            }
            String address = uri.getQueryParameter("a");
            String pin = uri.getQueryParameter("p");
            String device = uri.getQueryParameter("d");
            String target = uri.getQueryParameter("target");
            String expiryRaw = uri.getQueryParameter("e");
            if (address == null || address.trim().isEmpty() || pin == null || !pin.matches("\\d{8}")) {
                throw new IllegalArgumentException("The pairing QR is incomplete");
            }
            if (expiryRaw != null && !expiryRaw.isEmpty()) {
                long expiry = Long.parseLong(expiryRaw);
                if (System.currentTimeMillis() / 1000L > expiry) throw new IllegalArgumentException("This pairing QR has expired");
            }
            String type = "android".equalsIgnoreCase(target) ? "Android phone" : "Windows computer";
            String label = device == null || device.isEmpty() ? type : type + " " + device;
            final String finalAddress = address;
            final String finalPin = pin;
            new AlertDialog.Builder(this)
                .setTitle("Connect to " + label + "?")
                .setMessage("Address and expiring PIN will be filled automatically. The receiving device still shows final approval.")
                .setNegativeButton("Cancel", null)
                .setPositiveButton("Connect", (dialog, which) -> openController(finalAddress, finalPin))
                .show();
        } catch (Throwable error) {
            writeCrashLog(error);
            toast(error.getMessage() == null ? "Unable to read pairing QR" : error.getMessage());
        }
    }

    private void pasteConnectionDetails() {
        ClipboardManager clipboard = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
        if (clipboard == null || !clipboard.hasPrimaryClip()) {
            toast("Clipboard is empty");
            return;
        }
        ClipData clip = clipboard.getPrimaryClip();
        if (clip == null || clip.getItemCount() == 0) return;
        CharSequence value = clip.getItemAt(0).coerceToText(this);
        if (value == null) return;
        String raw = value.toString().trim();
        if (raw.startsWith("lctremote://")) {
            confirmPairingUri(raw);
        } else {
            addressInput.setText(raw);
            addressInput.setSelection(addressInput.length());
            haptic(18);
        }
    }

    private String normalizeAddress(String raw) {
        String address = raw == null ? "" : raw.trim();
        if (address.isEmpty()) return "";
        if (!address.startsWith("http://") && !address.startsWith("https://")) address = "http://" + address;
        Uri parsed = Uri.parse(address);
        if (parsed.getPort() == -1) {
            String base = address.endsWith("/") ? address.substring(0, address.length() - 1) : address;
            address = base + ":45911";
        }
        return address;
    }

    @SuppressLint({"SetJavaScriptEnabled", "AddJavascriptInterface"})
    private void openController(String rawAddress, String pairingPin) {
        String address = normalizeAddress(rawAddress);
        if (address.isEmpty()) {
            toast("Enter or scan a receiver address");
            return;
        }
        prefs.edit()
            .putString(KEY_ADDRESS, address.replaceFirst("^https?://", ""))
            .putString(KEY_PIN, pairingPin == null ? "" : pairingPin.trim())
            .apply();

        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(background);
        webView = new WebView(this);
        webView.setBackgroundColor(background);
        webView.setVerticalScrollBarEnabled(false);
        webView.setHorizontalScrollBarEnabled(false);
        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setDatabaseEnabled(false);
        settings.setLoadsImagesAutomatically(true);
        settings.setBuiltInZoomControls(false);
        settings.setDisplayZoomControls(false);
        settings.setSupportZoom(false);
        settings.setUseWideViewPort(true);
        settings.setLoadWithOverviewMode(false);
        settings.setTextZoom(100);
        settings.setMediaPlaybackRequiresUserGesture(true);
        settings.setCacheMode(WebSettings.LOAD_NO_CACHE);
        settings.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        settings.setUserAgentString(settings.getUserAgentString() + " LCTRemoteMobile/0.9");
        webView.addJavascriptInterface(new NativeBridge(), "LCTNative");

        progressBar = new ProgressBar(this);
        progressBar.setIndeterminate(true);
        FrameLayout.LayoutParams progressParams = new FrameLayout.LayoutParams(dp(42), dp(42), Gravity.CENTER);
        root.addView(webView, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        root.addView(progressBar, progressParams);

        webView.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                Uri uri = request.getUrl();
                if ("http".equals(uri.getScheme()) || "https".equals(uri.getScheme())) return false;
                try { startActivity(new Intent(Intent.ACTION_VIEW, uri)); } catch (ActivityNotFoundException ignored) { }
                return true;
            }
            @Override public void onPageFinished(WebView view, String url) {
                if (progressBar != null) progressBar.setVisibility(View.GONE);
            }
            @Override public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
                if (request.isForMainFrame()) {
                    if (progressBar != null) progressBar.setVisibility(View.GONE);
                    toast("Cannot reach the receiver. Check Wi-Fi, address, receiving status, and firewall.");
                }
            }
        });
        webView.setWebChromeClient(new WebChromeClient() {
            @Override public void onProgressChanged(WebView view, int newProgress) {
                if (progressBar != null) progressBar.setVisibility(newProgress >= 95 ? View.GONE : View.VISIBLE);
            }
            @Override public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback, FileChooserParams params) {
                if (fileChooserCallback != null) fileChooserCallback.onReceiveValue(null);
                fileChooserCallback = callback;
                try {
                    startActivityForResult(params.createIntent(), FILE_CHOOSER_REQUEST);
                } catch (ActivityNotFoundException error) {
                    fileChooserCallback = null;
                    toast("No file picker is available");
                    return false;
                }
                return true;
            }
        });
        setContentView(root);
        String separator = address.contains("?") ? "&" : "?";
        String controllerUrl = address + separator + "client=mobile&name=Android%20phone";
        if (pairingPin != null && !pairingPin.trim().isEmpty()) {
            controllerUrl += "&pairPin=" + Uri.encode(pairingPin.trim()) + "&autoPair=1";
        }
        webView.loadUrl(controllerUrl);
    }

    private void destroyWebView() {
        if (webView == null) return;
        try {
            webView.stopLoading();
            webView.removeJavascriptInterface("LCTNative");
            webView.destroy();
        } catch (Throwable ignored) { }
        webView = null;
    }

    private final class NativeBridge {
        @JavascriptInterface public void haptic(int milliseconds) {
            runOnUiThread(() -> MainActivity.this.haptic(milliseconds));
        }
        @JavascriptInterface public void sessionState(String state) {
            runOnUiThread(() -> {
                if ("active".equals(state)) enterImmersive(); else exitImmersive();
            });
        }
        @JavascriptInterface public void showKeyboard() {
            runOnUiThread(() -> {
                if (webView == null) return;
                webView.requestFocus();
                InputMethodManager manager = (InputMethodManager) getSystemService(Context.INPUT_METHOD_SERVICE);
                if (manager != null) manager.showSoftInput(webView, InputMethodManager.SHOW_IMPLICIT);
            });
        }
    }

    private void haptic(int milliseconds) {
        Vibrator vibrator = (Vibrator) getSystemService(Context.VIBRATOR_SERVICE);
        if (vibrator == null || !vibrator.hasVibrator()) return;
        int duration = Math.max(8, Math.min(milliseconds, 80));
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) vibrator.vibrate(VibrationEffect.createOneShot(duration, VibrationEffect.DEFAULT_AMPLITUDE));
        else vibrator.vibrate(duration);
    }

    @SuppressWarnings("deprecation")
    private void enterImmersive() {
        getWindow().getDecorView().setSystemUiVisibility(
            View.SYSTEM_UI_FLAG_LAYOUT_STABLE |
            View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION |
            View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN |
            View.SYSTEM_UI_FLAG_HIDE_NAVIGATION |
            View.SYSTEM_UI_FLAG_FULLSCREEN |
            View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
        );
    }

    @SuppressWarnings("deprecation")
    private void exitImmersive() {
        getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_VISIBLE);
    }

    private void copyText(String value, String message) {
        ClipboardManager clipboard = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
        if (clipboard != null) clipboard.setPrimaryClip(ClipData.newPlainText("LCT Remote", value));
        toast(message);
    }

    private void showAccessibilityDisclosure() {
        TextView disclosure = text(
            "LCT Remote Host uses Android Accessibility Service only after you enable it, and only during a visible, user-approved remote-support session. " +
            "It performs taps, swipes, Back/Home actions, and text entry requested by the connected controller. " +
            "It does not approve permissions, read passwords, make autonomous decisions, or hide the active screen-sharing notification. " +
            "You can disable the service at any time in Android Settings.",
            14,
            Color.rgb(30, 30, 30),
            Typeface.NORMAL
        );
        disclosure.setPadding(dp(20), dp(8), dp(20), dp(4));
        disclosure.setLineSpacing(dp(3), 1f);
        new AlertDialog.Builder(this)
            .setTitle("Accessibility Service disclosure")
            .setView(disclosure)
            .setNegativeButton("Not now", null)
            .setPositiveButton("I understand — open Settings", (dialog, which) -> openAccessibilitySettings())
            .show();
    }

    private void openAccessibilitySettings() {
        try { startActivity(new Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS)); }
        catch (ActivityNotFoundException error) { openAppSettings(); }
    }

    private void openAppSettings() {
        try { startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:" + getPackageName()))); }
        catch (ActivityNotFoundException ignored) { }
    }

    private void toast(String message) {
        Toast.makeText(this, message, Toast.LENGTH_LONG).show();
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        handlePairingIntent(intent);
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        IntentResult scanResult = IntentIntegrator.parseActivityResult(requestCode, resultCode, data);
        if (scanResult != null) {
            if (scanResult.getContents() != null) confirmPairingUri(scanResult.getContents());
            return;
        }
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == MEDIA_PROJECTION_REQUEST) {
            if (resultCode == RESULT_OK && data != null) startHostService(resultCode, data);
            else toast("Screen sharing was cancelled");
            return;
        }
        if (requestCode == FILE_CHOOSER_REQUEST && fileChooserCallback != null) {
            Uri[] result = WebChromeClient.FileChooserParams.parseResult(resultCode, data);
            fileChooserCallback.onReceiveValue(result);
            fileChooserCallback = null;
        }
    }

    @Override
    public void onRequestPermissionsResult(int requestCode, String[] permissions, int[] grantResults) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults);
        if (requestCode == NOTIFICATION_PERMISSION_REQUEST && projectionRequestPending) {
            projectionRequestPending = false;
            requestScreenCapture();
        }
    }

    @Override
    public void onBackPressed() {
        if (webView != null) {
            if (webView.canGoBack()) webView.goBack(); else showHome();
        } else super.onBackPressed();
    }

    @Override
    protected void onDestroy() {
        uiHandler.removeCallbacks(hostPoller);
        destroyWebView();
        super.onDestroy();
    }
}
