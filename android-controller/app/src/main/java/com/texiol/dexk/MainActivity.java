package com.texiol.dexk;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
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
import android.widget.LinearLayout;
import android.widget.ImageView;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import com.google.mlkit.vision.barcode.common.Barcode;
import com.google.mlkit.vision.codescanner.GmsBarcodeScanner;
import com.google.mlkit.vision.codescanner.GmsBarcodeScannerOptions;
import com.google.mlkit.vision.codescanner.GmsBarcodeScanning;


import java.io.File;
import java.io.FileOutputStream;
import java.io.PrintWriter;
import java.io.StringWriter;
import java.nio.charset.StandardCharsets;

public final class MainActivity extends Activity {
    private static final int FILE_CHOOSER_REQUEST = 701;
    private static final String PREFS = "texiol_dexk_controller_v1";
    private static final String KEY_ADDRESS = "address";
    private static final String KEY_PIN = "pin";

    private final int background = Color.rgb(7, 16, 31);
    private final int surface = Color.rgb(15, 26, 46);
    private final int surfaceRaised = Color.rgb(18, 31, 54);
    private final int line = Color.rgb(38, 53, 82);
    private final int muted = Color.rgb(161, 170, 189);
    private final int brand = Color.rgb(79, 70, 229);
    private final int success = Color.rgb(54, 211, 153);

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
        content.addView(text("Dexk could not start", 24, Color.WHITE, Typeface.BOLD));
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
        scroll.setPadding(0, 0, 0, navigationBarHeight() + dp(36));
        root.addView(scroll, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

        LinearLayout content = new LinearLayout(this);
        content.setOrientation(LinearLayout.VERTICAL);
        content.setPadding(dp(20), dp(24), dp(20), dp(52));
        scroll.addView(content, new ScrollView.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout top = new LinearLayout(this);
        top.setOrientation(LinearLayout.HORIZONTAL);
        top.setGravity(Gravity.CENTER_VERTICAL);
        ImageView logo = new ImageView(this);
        logo.setImageResource(com.texiol.dexk.R.drawable.ic_dexk);
        logo.setScaleType(ImageView.ScaleType.CENTER_INSIDE);
        top.addView(logo, new LinearLayout.LayoutParams(dp(50), dp(50)));
        LinearLayout titleBox = new LinearLayout(this);
        titleBox.setOrientation(LinearLayout.VERTICAL);
        titleBox.setPadding(dp(12), 0, 0, 0);
        titleBox.addView(text("Dexk", 21, Color.WHITE, Typeface.BOLD));
        titleBox.addView(text("by Texiol", 10, Color.rgb(142, 153, 177), Typeface.NORMAL));
        top.addView(titleBox, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        TextView state = text("● Ready", 10, success, Typeface.BOLD);
        state.setPadding(dp(12), dp(9), dp(12), dp(9));
        state.setBackground(outlined(Color.rgb(13, 43, 40), Color.rgb(25, 70, 62), 1, 99));
        top.addView(state);
        content.addView(top);

        LinearLayout hero = new LinearLayout(this);
        hero.setOrientation(LinearLayout.VERTICAL);
        hero.setPadding(dp(24), dp(25), dp(24), dp(24));
        hero.setBackground(gradientRounded(new int[]{Color.rgb(22, 30, 66), Color.rgb(48, 28, 94), Color.rgb(24, 48, 99)}, 24));
        ImageView heroLogo = new ImageView(this);
        heroLogo.setImageResource(com.texiol.dexk.R.drawable.ic_dexk);
        heroLogo.setScaleType(ImageView.ScaleType.CENTER_INSIDE);
        hero.addView(heroLogo, new LinearLayout.LayoutParams(dp(72), dp(72)));
        TextView headline = text("Control your\nWindows PC.", 31, Color.WHITE, Typeface.BOLD);
        headline.setLineSpacing(0, .94f);
        hero.addView(headline, marginTop(dp(18), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        TextView sub = text("Secure, low-latency control with a separate guide pointer before the Windows cursor is shared.", 13, Color.rgb(193, 201, 218), Typeface.NORMAL);
        sub.setLineSpacing(dp(3), 1f);
        hero.addView(sub, marginTop(dp(12), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        hero.addView(text("✓ Visible host approval     ✓ Expiring PIN\n✓ Touchpad + touchscreen     ✓ Multi-cursor guidance", 10, Color.rgb(176, 184, 255), Typeface.BOLD), marginTop(dp(18), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        content.addView(hero, marginTop(dp(28), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        content.addView(text("FAST CONNECT", 10, Color.rgb(151, 146, 255), Typeface.BOLD), marginTop(dp(28), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        Button scan = button("▦   Scan Windows QR code   →", true);
        scan.setTextSize(16);
        scan.setOnClickListener(v -> scanPairingQr());
        content.addView(scan, marginTop(dp(10), ViewGroup.LayoutParams.MATCH_PARENT, dp(64)));

        TextView or = text("────────────   or connect manually   ────────────", 10, Color.rgb(97, 110, 137), Typeface.NORMAL);
        or.setGravity(Gravity.CENTER);
        content.addView(or, marginTop(dp(22), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout card = card();
        card.addView(text("Connect manually", 21, Color.WHITE, Typeface.BOLD));
        card.addView(text("Use the direct address and 8-digit PIN shown by the receiving Windows PC.", 12, muted, Typeface.NORMAL), marginTop(dp(7), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        card.addView(text("HOST ADDRESS", 9, Color.rgb(145, 151, 255), Typeface.BOLD), marginTop(dp(20), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        addressInput = editField(prefs.getString(KEY_ADDRESS, "192.168.1.2:45911"), "192.168.1.10:45911");
        card.addView(addressInput, marginTop(dp(8), ViewGroup.LayoutParams.MATCH_PARENT, dp(58)));
        card.addView(text("ONE-TIME PIN", 9, Color.rgb(145, 151, 255), Typeface.BOLD), marginTop(dp(16), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        pinInput = editField(prefs.getString(KEY_PIN, ""), "8-digit PIN from your PC");
        pinInput.setInputType(android.text.InputType.TYPE_CLASS_NUMBER);
        card.addView(pinInput, marginTop(dp(8), ViewGroup.LayoutParams.MATCH_PARENT, dp(58)));

        LinearLayout actions = new LinearLayout(this);
        actions.setOrientation(LinearLayout.HORIZONTAL);
        Button paste = button("Paste", false);
        paste.setOnClickListener(v -> pasteConnectionDetails());
        Button connect = button("Connect securely  →", true);
        connect.setOnClickListener(v -> openController(addressInput.getText().toString(), pinInput.getText().toString()));
        actions.addView(paste, new LinearLayout.LayoutParams(0, dp(56), .28f));
        LinearLayout.LayoutParams connectParams = new LinearLayout.LayoutParams(0, dp(56), .72f);
        connectParams.leftMargin = dp(10);
        actions.addView(connect, connectParams);
        card.addView(actions, marginTop(dp(15), ViewGroup.LayoutParams.MATCH_PARENT, dp(56)));
        content.addView(card, marginTop(dp(18), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout trust = card();
        trust.addView(text("This phone controls a PC", 16, Color.WHITE, Typeface.BOLD));
        trust.addView(text("Phone hosting and phone-screen mirroring are not included. The app has no Accessibility Service, MediaProjection, unattended access, or QR generator.", 11, muted, Typeface.NORMAL), marginTop(dp(8), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        content.addView(trust, marginTop(dp(16), ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        setContentView(root);
    }

    private void scanPairingQr() {
        try {
            GmsBarcodeScannerOptions options = new GmsBarcodeScannerOptions.Builder()
                .setBarcodeFormats(Barcode.FORMAT_QR_CODE)
                .enableAutoZoom()
                .build();
            GmsBarcodeScanner scanner = GmsBarcodeScanning.getClient(this, options);
            scanner.startScan()
                .addOnSuccessListener(barcode -> {
                    String rawValue = barcode.getRawValue();
                    if (rawValue == null || rawValue.trim().isEmpty()) {
                        toast("The scanned QR did not contain pairing details");
                        return;
                    }
                    confirmPairingUri(rawValue);
                })
                .addOnCanceledListener(() -> toast("QR scan cancelled"))
                .addOnFailureListener(error -> {
                    writeCrashLog(error);
                    toast("QR scanner could not start. Update Google Play services and try again.");
                });
        } catch (Throwable error) {
            writeCrashLog(error);
            toast("QR scanner could not start");
        }
    }

    private void handlePairingIntent(Intent intent) {
        if (intent == null || intent.getData() == null) return;
        Uri uri = intent.getData();
        if ("dexk".equalsIgnoreCase(uri.getScheme()) && "pair".equalsIgnoreCase(uri.getHost())) {
            confirmPairingUri(uri.toString());
        }
    }

    private void confirmPairingUri(String raw) {
        try {
            Uri uri = Uri.parse(raw);
            if (!"dexk".equalsIgnoreCase(uri.getScheme()) || !"pair".equalsIgnoreCase(uri.getHost())) {
                throw new IllegalArgumentException("This is not a Dexk pairing QR");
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
        if (raw.startsWith("dexk://pair")) {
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
        settings.setUserAgentString(settings.getUserAgentString() + " TexiolDexkMobile/1.1.0");
        webView.addJavascriptInterface(new NativeBridge(), "DexkNative");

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
        @JavascriptInterface public String loadControllerPreferences() { return prefs == null ? "" : prefs.getString("controller_preferences_json", ""); }
        @JavascriptInterface public void saveControllerPreferences(String json) { if (prefs != null && json != null && json.length() <= 16384) prefs.edit().putString("controller_preferences_json", json).apply(); }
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
            webView.removeJavascriptInterface("DexkNative");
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
        if (clipboard != null) clipboard.setPrimaryClip(ClipData.newPlainText("Dexk", value));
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
        view.setBackground(primary ? gradientRounded(new int[]{brand, Color.rgb(124, 58, 237), Color.rgb(37, 99, 235)}, 14) : outlined(surfaceRaised, line, 1, 14));
        view.setPadding(dp(14), 0, dp(14), 0);
        return view;
    }

    private GradientDrawable gradientRounded(int[] colors, float radiusDp) {
        GradientDrawable drawable = new GradientDrawable(GradientDrawable.Orientation.TL_BR, colors);
        drawable.setCornerRadius(dp(Math.round(radiusDp)));
        return drawable;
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
