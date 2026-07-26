package com.laconfianza.lctremote;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.graphics.Bitmap;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Bundle;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.provider.Settings;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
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
import java.nio.charset.StandardCharsets;

public final class MainActivity extends Activity {
    private static final int FILE_CHOOSER_REQUEST = 701;
    private static final String PREFS = "lct_remote_controller_v1";
    private static final String KEY_ADDRESS = "address";
    private static final String KEY_PIN = "pin";

    private final int background = Color.rgb(8, 13, 23);
    private final int surface = Color.rgb(17, 24, 39);
    private final int surfaceRaised = Color.rgb(23, 32, 51);
    private final int line = Color.rgb(44, 56, 79);
    private final int muted = Color.rgb(157, 169, 191);
    private final int brand = Color.rgb(92, 108, 255);
    private final int success = Color.rgb(45, 196, 142);

    private SharedPreferences prefs;
    private EditText addressInput;
    private EditText pinInput;
    private WebView webView;
    private ProgressBar progressBar;
    private ValueCallback<Uri[]> fileChooserCallback;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        installCrashLogger();
        super.onCreate(savedInstanceState);
        try {
            prefs = getSharedPreferences(PREFS, MODE_PRIVATE);
            Window window = getWindow();
            window.setStatusBarColor(background);
            window.setNavigationBarColor(background);
            showHome();
            handlePairingIntent(getIntent());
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
            try (FileOutputStream output = new FileOutputStream(new File(getFilesDir(), "last_crash.txt"), false)) {
                output.write(writer.toString().getBytes(StandardCharsets.UTF_8));
            }
        } catch (Throwable ignored) { }
    }

    private void showStartupFailure(Throwable error) {
        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(background);
        LinearLayout content = new LinearLayout(this);
        content.setOrientation(LinearLayout.VERTICAL);
        content.setPadding(dp(24), dp(48), dp(24), dp(32));
        content.addView(text("LCT Remote could not start", 24, Color.WHITE, Typeface.BOLD));
        TextView detail = text(error.getClass().getSimpleName() + ": " + String.valueOf(error.getMessage()), 12, Color.rgb(255, 180, 180), Typeface.NORMAL);
        content.addView(detail, marginTop(dp(14), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        Button settings = button("Open app settings", false);
        settings.setOnClickListener(v -> openAppSettings());
        content.addView(settings, marginTop(dp(24), ViewGroup.LayoutParams.MATCH_PARENT, dp(54)));
        root.addView(content, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        setContentView(root);
    }

    private void showHome() {
        exitImmersive();
        destroyWebView();
        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(background);

        ScrollView scroll = new ScrollView(this);
        scroll.setFillViewport(true);
        scroll.setClipToPadding(false);
        scroll.setPadding(0, 0, 0, navigationBarHeight() + dp(32));
        root.addView(scroll, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

        LinearLayout content = new LinearLayout(this);
        content.setOrientation(LinearLayout.VERTICAL);
        content.setPadding(dp(20), dp(24), dp(20), dp(42));
        scroll.addView(content, new ScrollView.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout top = new LinearLayout(this);
        top.setOrientation(LinearLayout.HORIZONTAL);
        top.setGravity(Gravity.CENTER_VERTICAL);
        TextView logo = text("L", 21, Color.WHITE, Typeface.BOLD);
        logo.setGravity(Gravity.CENTER);
        logo.setBackground(rounded(brand, 14));
        top.addView(logo, new LinearLayout.LayoutParams(dp(46), dp(46)));
        LinearLayout titleBox = new LinearLayout(this);
        titleBox.setOrientation(LinearLayout.VERTICAL);
        titleBox.setPadding(dp(12), 0, 0, 0);
        titleBox.addView(text("LCT Remote Controller", 17, Color.WHITE, Typeface.BOLD));
        TextView edition = text("PLAY-FRIENDLY CONTROLLER", 9, Color.rgb(143, 161, 255), Typeface.BOLD);
        edition.setLetterSpacing(.10f);
        titleBox.addView(edition);
        top.addView(titleBox, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        TextView state = text("● Ready", 10, success, Typeface.BOLD);
        state.setPadding(dp(10), dp(8), dp(10), dp(8));
        state.setBackground(rounded(Color.rgb(17, 47, 43), 99));
        top.addView(state);
        content.addView(top);

        TextView headline = text("Control a computer\nwithout risky host permissions.", 30, Color.WHITE, Typeface.BOLD);
        headline.setLineSpacing(0, .95f);
        content.addView(headline, marginTop(dp(30), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        TextView sub = text("Scan the receiving device's QR or connect manually. This Controller edition does not request Accessibility Service or screen-capture permissions.", 14, muted, Typeface.NORMAL);
        sub.setLineSpacing(dp(3), 1f);
        content.addView(sub, marginTop(dp(12), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout card = card();
        TextView kicker = text("CONNECT TO A RECEIVER", 10, Color.rgb(143, 161, 255), Typeface.BOLD);
        kicker.setLetterSpacing(.10f);
        card.addView(kicker);
        card.addView(text("Scan QR or enter details", 21, Color.WHITE, Typeface.BOLD), marginTop(dp(7), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        TextView cardText = text("The receiving Windows PC or Android Host displays an expiring QR and still asks for final approval.", 12, muted, Typeface.NORMAL);
        cardText.setPadding(0, dp(8), 0, 0);
        card.addView(cardText);

        Button scan = button("Scan receiver QR   ▦", true);
        scan.setOnClickListener(v -> scanPairingQr());
        card.addView(scan, marginTop(dp(18), ViewGroup.LayoutParams.MATCH_PARENT, dp(58)));

        TextView divider = text("OR CONNECT MANUALLY", 9, Color.rgb(104, 118, 145), Typeface.BOLD);
        divider.setGravity(Gravity.CENTER);
        divider.setLetterSpacing(.10f);
        card.addView(divider, marginTop(dp(18), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        addressInput = editField(prefs.getString(KEY_ADDRESS, "192.168.1.2:45911"), "Remote address");
        card.addView(addressInput, marginTop(dp(16), ViewGroup.LayoutParams.MATCH_PARENT, dp(58)));
        pinInput = editField(prefs.getString(KEY_PIN, ""), "8-digit one-time PIN");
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

        Button showQr = button("Show these details as QR", false);
        showQr.setOnClickListener(v -> showPairingQr());
        card.addView(showQr, marginTop(dp(10), ViewGroup.LayoutParams.MATCH_PARENT, dp(52)));
        content.addView(card, marginTop(dp(24), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout trust = card();
        trust.addView(text("Why this edition installs more safely", 17, Color.WHITE, Typeface.BOLD));
        trust.addView(text("• No Accessibility Service\n• No MediaProjection screen sharing\n• No foreground host service\n• No background start or unattended access\n• Camera opens only when you tap Scan QR", 12, muted, Typeface.NORMAL), marginTop(dp(10), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        content.addView(trust, marginTop(dp(18), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        setContentView(root);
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

    private void showPairingQr() {
        String address = normalizeAddress(addressInput == null ? "" : addressInput.getText().toString());
        String pin = pinInput == null ? "" : pinInput.getText().toString().trim();
        if (address.isEmpty()) {
            toast("Enter a receiver address first");
            return;
        }
        if (!pin.matches("\\d{8}")) {
            toast("Enter the receiver's 8-digit PIN before generating a QR");
            return;
        }
        String rawAddress = address.replaceFirst("^https?://", "");
        String pairUri = "lctremote://pair?a=" + Uri.encode(rawAddress) + "&p=" + Uri.encode(pin) + "&target=windows&d=Shared%20connection";
        try {
            Bitmap bitmap = new BarcodeEncoder().encodeBitmap(pairUri, BarcodeFormat.QR_CODE, 900, 900);
            ImageView image = new ImageView(this);
            image.setImageBitmap(bitmap);
            image.setAdjustViewBounds(true);
            image.setPadding(dp(16), dp(16), dp(16), dp(16));
            image.setBackgroundColor(Color.WHITE);
            new AlertDialog.Builder(this)
                .setTitle("Pairing QR")
                .setMessage("Another LCT Remote device can scan this invitation. The receiver still controls approval.")
                .setView(image)
                .setNeutralButton("Copy link", (dialog, which) -> copyText(pairUri, "Pairing link copied"))
                .setPositiveButton("Done", null)
                .show();
        } catch (Throwable error) {
            writeCrashLog(error);
            toast("Unable to generate QR");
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
            String expiryRaw = uri.getQueryParameter("e");
            if (address == null || address.trim().isEmpty()) throw new IllegalArgumentException("Pairing address is missing");
            if (pin != null && !pin.isEmpty() && !pin.matches("\\d{8}")) throw new IllegalArgumentException("Pairing PIN is invalid");
            if (expiryRaw != null && !expiryRaw.isEmpty() && System.currentTimeMillis() / 1000L > Long.parseLong(expiryRaw)) {
                throw new IllegalArgumentException("This pairing QR has expired");
            }
            final String finalAddress = address;
            final String finalPin = pin == null ? "" : pin;
            new AlertDialog.Builder(this)
                .setTitle("Connect to this receiver?")
                .setMessage(address + (finalPin.isEmpty() ? "" : "\nPIN: " + finalPin))
                .setNegativeButton("Cancel", null)
                .setPositiveButton("Open controller", (dialog, which) -> openController(finalAddress, finalPin))
                .show();
        } catch (Throwable error) {
            toast(error.getMessage() == null ? "Invalid pairing QR" : error.getMessage());
        }
    }

    private void pasteConnectionDetails() {
        ClipboardManager clipboard = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
        if (clipboard == null || !clipboard.hasPrimaryClip() || clipboard.getPrimaryClip() == null || clipboard.getPrimaryClip().getItemCount() == 0) {
            toast("Clipboard is empty");
            return;
        }
        CharSequence value = clipboard.getPrimaryClip().getItemAt(0).coerceToText(this);
        if (value == null) return;
        String raw = value.toString().trim();
        if (raw.startsWith("lctremote://pair")) {
            confirmPairingUri(raw);
            return;
        }
        String[] parts = raw.split("\\s+");
        if (parts.length > 0) addressInput.setText(parts[0]);
        for (String part : parts) if (part.matches("\\d{8}")) pinInput.setText(part);
    }

    private void openController(String rawAddress, String pairingPin) {
        String address = normalizeAddress(rawAddress);
        if (address.isEmpty()) {
            toast("Enter the receiver address");
            return;
        }
        String pin = pairingPin == null ? "" : pairingPin.trim();
        if (!pin.isEmpty() && !pin.matches("\\d{8}")) {
            toast("PIN must contain 8 digits");
            return;
        }
        prefs.edit().putString(KEY_ADDRESS, rawAddress.trim()).putString(KEY_PIN, pin).apply();
        showController(address, pin);
    }

    private String normalizeAddress(String raw) {
        String value = raw == null ? "" : raw.trim();
        if (value.isEmpty()) return "";
        if (!value.startsWith("http://") && !value.startsWith("https://")) value = "http://" + value;
        if (!value.contains("/remote")) {
            if (value.endsWith("/")) value += "remote"; else value += "/remote";
        }
        return value;
    }

    private void showController(String address, String pairingPin) {
        enterImmersive();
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
        settings.setUserAgentString(settings.getUserAgentString() + " LCTRemoteController/0.9.1");
        webView.addJavascriptInterface(new NativeBridge(), "LCTNative");

        progressBar = new ProgressBar(this);
        progressBar.setIndeterminate(true);
        root.addView(webView, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        root.addView(progressBar, new FrameLayout.LayoutParams(dp(42), dp(42), Gravity.CENTER));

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
        String controllerUrl = address + separator + "client=mobile&name=Android%20controller";
        if (!pairingPin.isEmpty()) controllerUrl += "&pairPin=" + Uri.encode(pairingPin) + "&autoPair=1";
        webView.loadUrl(controllerUrl);
    }

    private final class NativeBridge {
        @JavascriptInterface public void haptic(int milliseconds) { runOnUiThread(() -> MainActivity.this.haptic(milliseconds)); }
        @JavascriptInterface public void sessionState(String state) { runOnUiThread(() -> { if ("active".equals(state)) enterImmersive(); else exitImmersive(); }); }
        @JavascriptInterface public void showKeyboard() {
            runOnUiThread(() -> {
                if (webView == null) return;
                webView.requestFocus();
                InputMethodManager manager = (InputMethodManager) getSystemService(Context.INPUT_METHOD_SERVICE);
                if (manager != null) manager.showSoftInput(webView, InputMethodManager.SHOW_IMPLICIT);
            });
        }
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

    private void haptic(int milliseconds) {
        Vibrator vibrator = (Vibrator) getSystemService(Context.VIBRATOR_SERVICE);
        if (vibrator == null || !vibrator.hasVibrator()) return;
        int duration = Math.max(8, Math.min(milliseconds, 80));
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.O) vibrator.vibrate(VibrationEffect.createOneShot(duration, VibrationEffect.DEFAULT_AMPLITUDE));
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
    private void exitImmersive() { getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_VISIBLE); }

    private void copyText(String value, String message) {
        ClipboardManager clipboard = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
        if (clipboard != null) clipboard.setPrimaryClip(ClipData.newPlainText("LCT Remote", value));
        toast(message);
    }

    private void openAppSettings() {
        try { startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:" + getPackageName()))); }
        catch (ActivityNotFoundException ignored) { }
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

    private LinearLayout card() {
        LinearLayout card = new LinearLayout(this);
        card.setOrientation(LinearLayout.VERTICAL);
        card.setPadding(dp(18), dp(18), dp(18), dp(18));
        card.setBackground(outlined(surface, line, 1, 20));
        return card;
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

    private LinearLayout.LayoutParams marginTop(int top, int width, int height) {
        LinearLayout.LayoutParams params = new LinearLayout.LayoutParams(width, height);
        params.topMargin = top;
        return params;
    }

    private int dp(int value) { return Math.round(value * getResources().getDisplayMetrics().density); }

    private int navigationBarHeight() {
        int id = getResources().getIdentifier("navigation_bar_height", "dimen", "android");
        return id > 0 ? getResources().getDimensionPixelSize(id) : 0;
    }

    private void toast(String message) { Toast.makeText(this, message, Toast.LENGTH_LONG).show(); }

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
        if (requestCode == FILE_CHOOSER_REQUEST && fileChooserCallback != null) {
            Uri[] result = WebChromeClient.FileChooserParams.parseResult(resultCode, data);
            fileChooserCallback.onReceiveValue(result);
            fileChooserCallback = null;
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
        destroyWebView();
        super.onDestroy();
    }
}
