package com.laconfianza.lctremote;

import android.annotation.SuppressLint;
import android.app.Activity;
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
import android.os.Build;
import android.os.Bundle;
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
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

public final class MainActivity extends Activity {
    private static final int FILE_CHOOSER_REQUEST = 701;
    private static final String PREFS = "lct_remote_v6";
    private static final String KEY_ADDRESS = "address";

    private final int background = Color.rgb(9, 13, 22);
    private final int surface = Color.rgb(17, 24, 39);
    private final int surfaceRaised = Color.rgb(22, 31, 49);
    private final int line = Color.rgb(43, 54, 76);
    private final int muted = Color.rgb(150, 162, 184);
    private final int brand = Color.rgb(92, 108, 255);

    private WebView webView;
    private ProgressBar progressBar;
    private ValueCallback<Uri[]> fileChooserCallback;
    private EditText addressInput;
    private SharedPreferences prefs;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        prefs = getSharedPreferences(PREFS, MODE_PRIVATE);
        Window window = getWindow();
        window.setStatusBarColor(background);
        window.setNavigationBarColor(background);
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        showAddressScreen();
    }

    private int dp(int value) {
        return Math.round(value * getResources().getDisplayMetrics().density);
    }

    private GradientDrawable rounded(int color, float radiusDp) {
        GradientDrawable drawable = new GradientDrawable();
        drawable.setColor(color);
        drawable.setCornerRadius(dp((int) radiusDp));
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

    private LinearLayout row() {
        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.setGravity(Gravity.CENTER_VERTICAL);
        return row;
    }

    private void showAddressScreen() {
        exitImmersive();
        if (webView != null) {
            webView.stopLoading();
            webView.removeJavascriptInterface("LCTNative");
            webView.destroy();
            webView = null;
        }

        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(background);
        ScrollView scroll = new ScrollView(this);
        scroll.setFillViewport(true);
        scroll.setClipToPadding(false);
        FrameLayout.LayoutParams scrollParams = new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT);
        root.addView(scroll, scrollParams);

        LinearLayout content = new LinearLayout(this);
        content.setOrientation(LinearLayout.VERTICAL);
        content.setPadding(dp(20), dp(28), dp(20), dp(34));
        scroll.addView(content, new ScrollView.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout top = row();
        TextView logo = text("L", 21, Color.WHITE, Typeface.BOLD);
        logo.setGravity(Gravity.CENTER);
        logo.setBackground(rounded(brand, 14));
        top.addView(logo, new LinearLayout.LayoutParams(dp(44), dp(44)));

        LinearLayout brandCopy = new LinearLayout(this);
        brandCopy.setOrientation(LinearLayout.VERTICAL);
        brandCopy.setPadding(dp(11), 0, 0, 0);
        TextView product = text("LCT Remote", 16, Color.WHITE, Typeface.BOLD);
        TextView edition = text("MOBILE CONTROLLER", 9, Color.rgb(132, 147, 174), Typeface.BOLD);
        edition.setLetterSpacing(.12f);
        brandCopy.addView(product);
        brandCopy.addView(edition);
        top.addView(brandCopy, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));

        TextView secure = text("●  LAN / VPN", 10, Color.rgb(74, 210, 158), Typeface.BOLD);
        secure.setPadding(dp(10), dp(7), dp(10), dp(7));
        secure.setBackground(rounded(Color.rgb(19, 48, 46), 99));
        top.addView(secure);
        content.addView(top);

        TextView eyebrow = text("REMOTE DESKTOP WORKSPACE", 10, Color.rgb(143, 161, 255), Typeface.BOLD);
        eyebrow.setLetterSpacing(.13f);
        LinearLayout.LayoutParams eyebrowParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        eyebrowParams.topMargin = dp(36);
        content.addView(eyebrow, eyebrowParams);

        TextView title = text("Your computer,\ninside your hand.", 34, Color.WHITE, Typeface.BOLD);
        title.setLineSpacing(0, .95f);
        LinearLayout.LayoutParams titleParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        titleParams.topMargin = dp(8);
        content.addView(title, titleParams);

        TextView subtitle = text("Connect to a Windows host with direct touch, laptop-style trackpad, separate participant cursor, keyboard, clipboard, and file transfer.", 14, muted, Typeface.NORMAL);
        subtitle.setLineSpacing(dp(3), 1.0f);
        LinearLayout.LayoutParams subtitleParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        subtitleParams.topMargin = dp(14);
        content.addView(subtitle, subtitleParams);

        LinearLayout card = new LinearLayout(this);
        card.setOrientation(LinearLayout.VERTICAL);
        card.setPadding(dp(18), dp(19), dp(18), dp(18));
        card.setBackground(outlined(surface, line, 1, 22));
        LinearLayout.LayoutParams cardParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        cardParams.topMargin = dp(28);
        content.addView(card, cardParams);

        TextView step = text("CONNECT TO A COMPUTER", 10, Color.rgb(143, 161, 255), Typeface.BOLD);
        step.setLetterSpacing(.11f);
        card.addView(step);
        TextView prompt = text("Enter the direct address shown on Windows", 18, Color.WHITE, Typeface.BOLD);
        LinearLayout.LayoutParams promptParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        promptParams.topMargin = dp(7);
        card.addView(prompt, promptParams);

        TextView label = text("REMOTE ADDRESS", 9, Color.rgb(129, 143, 168), Typeface.BOLD);
        label.setLetterSpacing(.08f);
        LinearLayout.LayoutParams labelParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        labelParams.topMargin = dp(22);
        card.addView(label, labelParams);

        LinearLayout addressRow = row();
        addressRow.setPadding(dp(12), 0, dp(8), 0);
        addressRow.setBackground(outlined(Color.rgb(13, 20, 34), line, 1, 14));
        addressInput = new EditText(this);
        addressInput.setText(prefs.getString(KEY_ADDRESS, "192.168.1.2:45911"));
        addressInput.setTextColor(Color.WHITE);
        addressInput.setHintTextColor(Color.rgb(98, 111, 135));
        addressInput.setSingleLine(true);
        addressInput.setTextSize(15);
        addressInput.setBackgroundColor(Color.TRANSPARENT);
        addressInput.setPadding(0, 0, dp(8), 0);
        addressRow.addView(addressInput, new LinearLayout.LayoutParams(0, dp(58), 1));

        Button paste = new Button(this);
        paste.setText("Paste");
        paste.setTextColor(Color.rgb(201, 209, 255));
        paste.setTextSize(11);
        paste.setAllCaps(false);
        paste.setTypeface(Typeface.DEFAULT_BOLD);
        paste.setBackground(outlined(surfaceRaised, Color.rgb(58, 72, 101), 1, 10));
        addressRow.addView(paste, new LinearLayout.LayoutParams(dp(72), dp(40)));
        paste.setOnClickListener(v -> pasteAddress());
        LinearLayout.LayoutParams addressParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(58));
        addressParams.topMargin = dp(8);
        card.addView(addressRow, addressParams);

        Button connect = new Button(this);
        connect.setText("Open mobile controller   →");
        connect.setTextColor(Color.WHITE);
        connect.setTextSize(15);
        connect.setTypeface(Typeface.DEFAULT_BOLD);
        connect.setAllCaps(false);
        connect.setBackground(rounded(brand, 14));
        LinearLayout.LayoutParams buttonParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(56));
        buttonParams.topMargin = dp(14);
        card.addView(connect, buttonParams);
        connect.setOnClickListener(v -> openController(addressInput.getText().toString()));

        String recent = prefs.getString(KEY_ADDRESS, "");
        if (!recent.isEmpty()) {
            TextView recentView = text("Recent  ·  " + recent, 11, Color.rgb(155, 169, 194), Typeface.NORMAL);
            recentView.setPadding(dp(2), dp(15), dp(2), dp(2));
            recentView.setOnClickListener(v -> addressInput.setText(recent));
            card.addView(recentView);
        }

        LinearLayout features = new LinearLayout(this);
        features.setOrientation(LinearLayout.VERTICAL);
        LinearLayout.LayoutParams featuresParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        featuresParams.topMargin = dp(22);
        content.addView(features, featuresParams);
        addFeature(features, "☝", "Touch that lands correctly", "Direct touch maps only inside the rendered desktop, with tap, drag, long-press, two-finger scroll, pinch zoom, and fit-to-screen.");
        addFeature(features, "✦", "A separate collaboration cursor", "Start in Pointer mode without moving the host cursor. Switch to Control only when the host allows it.");
        addFeature(features, "⌨", "A complete control dock", "Keyboard, Space, Enter, Escape, Backspace, clicks, clipboard, files, fullscreen, and trackpad are one tap away.");

        TextView settings = text("App settings and network help", 12, Color.rgb(135, 150, 179), Typeface.BOLD);
        settings.setGravity(Gravity.CENTER);
        settings.setPadding(0, dp(26), 0, dp(8));
        settings.setOnClickListener(v -> {
            try {
                startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:" + getPackageName())));
            } catch (ActivityNotFoundException ignored) { }
        });
        content.addView(settings);
        setContentView(root);
    }

    private void addFeature(LinearLayout parent, String iconText, String title, String description) {
        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.setGravity(Gravity.TOP);
        row.setPadding(dp(15), dp(15), dp(15), dp(15));
        row.setBackground(outlined(surface, line, 1, 16));
        LinearLayout.LayoutParams rowParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        rowParams.bottomMargin = dp(10);
        parent.addView(row, rowParams);

        TextView icon = text(iconText, 20, Color.rgb(151, 165, 255), Typeface.NORMAL);
        icon.setGravity(Gravity.CENTER);
        icon.setBackground(rounded(Color.rgb(32, 41, 68), 12));
        row.addView(icon, new LinearLayout.LayoutParams(dp(44), dp(44)));

        LinearLayout copy = new LinearLayout(this);
        copy.setOrientation(LinearLayout.VERTICAL);
        copy.setPadding(dp(13), 0, 0, 0);
        TextView titleView = text(title, 14, Color.WHITE, Typeface.BOLD);
        TextView descriptionView = text(description, 11, muted, Typeface.NORMAL);
        descriptionView.setLineSpacing(dp(2), 1.0f);
        LinearLayout.LayoutParams descriptionParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        descriptionParams.topMargin = dp(4);
        copy.addView(titleView);
        copy.addView(descriptionView, descriptionParams);
        row.addView(copy, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
    }

    private void pasteAddress() {
        ClipboardManager clipboard = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
        if (clipboard != null && clipboard.hasPrimaryClip()) {
            ClipData clip = clipboard.getPrimaryClip();
            if (clip != null && clip.getItemCount() > 0) {
                CharSequence value = clip.getItemAt(0).coerceToText(this);
                if (value != null) {
                    addressInput.setText(value.toString().trim());
                    addressInput.setSelection(addressInput.length());
                    haptic(18);
                    return;
                }
            }
        }
        Toast.makeText(this, "Clipboard has no address", Toast.LENGTH_SHORT).show();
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
    private void openController(String rawAddress) {
        String address = normalizeAddress(rawAddress);
        if (address.isEmpty()) {
            Toast.makeText(this, "Enter the Windows direct address", Toast.LENGTH_SHORT).show();
            return;
        }
        prefs.edit().putString(KEY_ADDRESS, address.replaceFirst("^https?://", "")).apply();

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
        settings.setUserAgentString(settings.getUserAgentString() + " LCTRemoteMobile/0.6");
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
                progressBar.setVisibility(View.GONE);
            }
            @Override public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
                if (request.isForMainFrame()) {
                    progressBar.setVisibility(View.GONE);
                    Toast.makeText(MainActivity.this, "Cannot reach the Windows host. Check Wi-Fi, address, receiving status, and firewall.", Toast.LENGTH_LONG).show();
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
                } catch (ActivityNotFoundException e) {
                    fileChooserCallback = null;
                    Toast.makeText(MainActivity.this, "No file picker is available", Toast.LENGTH_SHORT).show();
                    return false;
                }
                return true;
            }
        });
        setContentView(root);
        String separator = address.contains("?") ? "&" : "?";
        webView.loadUrl(address + separator + "client=mobile&name=Android%20phone");
    }

    private final class NativeBridge {
        @JavascriptInterface public void haptic(int milliseconds) {
            runOnUiThread(() -> MainActivity.this.haptic(milliseconds));
        }
        @JavascriptInterface public void sessionState(String state) {
            runOnUiThread(() -> {
                if ("active".equals(state)) enterImmersive();
                else exitImmersive();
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

    private void enterImmersive() {
        getWindow().getDecorView().setSystemUiVisibility(
            View.SYSTEM_UI_FLAG_LAYOUT_STABLE |
            View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION |
            View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN |
            View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
        );
    }

    private void exitImmersive() {
        getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_LAYOUT_STABLE);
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

    @Override public void onBackPressed() {
        if (webView != null) {
            if (webView.canGoBack()) webView.goBack();
            else showAddressScreen();
        } else super.onBackPressed();
    }

    @Override protected void onDestroy() {
        if (fileChooserCallback != null) fileChooserCallback.onReceiveValue(null);
        if (webView != null) webView.destroy();
        super.onDestroy();
    }
}
