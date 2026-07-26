package com.laconfianza.lctremote;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.graphics.Color;
import android.net.Uri;
import android.os.Bundle;
import android.provider.Settings;
import android.view.Gravity;
import android.view.View;
import android.view.WindowManager;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;

public final class MainActivity extends Activity {
    private static final int FILE_CHOOSER_REQUEST = 701;
    private static final String PREFS = "lct_remote";
    private WebView webView;
    private ValueCallback<Uri[]> fileChooserCallback;
    private LinearLayout connectPanel;
    private EditText addressInput;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        showAddressScreen();
    }

    private int dp(int value) {
        return Math.round(value * getResources().getDisplayMetrics().density);
    }

    private TextView text(String value, int sp, int color) {
        TextView v = new TextView(this);
        v.setText(value);
        v.setTextSize(sp);
        v.setTextColor(color);
        return v;
    }

    private void showAddressScreen() {
        connectPanel = new LinearLayout(this);
        connectPanel.setOrientation(LinearLayout.VERTICAL);
        connectPanel.setPadding(dp(24), dp(34), dp(24), dp(24));
        connectPanel.setGravity(Gravity.CENTER_HORIZONTAL);
        connectPanel.setBackgroundColor(Color.rgb(13, 18, 32));

        TextView mark = text("L", 25, Color.WHITE);
        mark.setGravity(Gravity.CENTER);
        mark.setBackgroundColor(Color.rgb(91, 124, 250));
        connectPanel.addView(mark, new LinearLayout.LayoutParams(dp(56), dp(56)));

        TextView title = text("LCT Remote Controller", 25, Color.WHITE);
        LinearLayout.LayoutParams titleParams = new LinearLayout.LayoutParams(-1, -2);
        titleParams.topMargin = dp(22);
        connectPanel.addView(title, titleParams);

        TextView subtitle = text("Enter the Windows direct address shown by the host. This build is intended for a trusted LAN or VPN.", 14, Color.rgb(153, 166, 190));
        subtitle.setLineSpacing(0, 1.2f);
        LinearLayout.LayoutParams subParams = new LinearLayout.LayoutParams(-1, -2);
        subParams.topMargin = dp(10);
        connectPanel.addView(subtitle, subParams);

        addressInput = new EditText(this);
        addressInput.setText(getPreferences(MODE_PRIVATE).getString("address", "http://192.168.1.2:45911"));
        addressInput.setTextColor(Color.WHITE);
        addressInput.setHintTextColor(Color.GRAY);
        addressInput.setSingleLine(true);
        addressInput.setTextSize(16);
        addressInput.setPadding(dp(14), dp(13), dp(14), dp(13));
        addressInput.setBackgroundColor(Color.rgb(21, 28, 45));
        LinearLayout.LayoutParams inputParams = new LinearLayout.LayoutParams(-1, dp(56));
        inputParams.topMargin = dp(28);
        connectPanel.addView(addressInput, inputParams);

        Button connect = new Button(this);
        connect.setText("Open controller");
        connect.setTextColor(Color.WHITE);
        connect.setTextSize(16);
        connect.setAllCaps(false);
        connect.setBackgroundColor(Color.rgb(91, 124, 250));
        LinearLayout.LayoutParams buttonParams = new LinearLayout.LayoutParams(-1, dp(56));
        buttonParams.topMargin = dp(14);
        connectPanel.addView(connect, buttonParams);
        connect.setOnClickListener(v -> openController(addressInput.getText().toString()));

        TextView settings = text("Wi-Fi help / clear app data", 13, Color.rgb(140, 157, 190));
        settings.setPadding(0, dp(28), 0, dp(16));
        settings.setOnClickListener(v -> {
            try {
                Intent intent = new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:" + getPackageName()));
                startActivity(intent);
            } catch (ActivityNotFoundException ignored) { }
        });
        connectPanel.addView(settings);
        setContentView(connectPanel);
    }

    @SuppressLint("SetJavaScriptEnabled")
    private void openController(String rawAddress) {
        String address = rawAddress == null ? "" : rawAddress.trim();
        if (!address.startsWith("http://") && !address.startsWith("https://")) address = "http://" + address;
        if (!address.matches("https?://.+:\\d+.*")) {
            if (address.endsWith("/")) address = address.substring(0, address.length() - 1);
            address += ":45911";
        }
        getPreferences(MODE_PRIVATE).edit().putString("address", address).apply();

        webView = new WebView(this);
        webView.setBackgroundColor(Color.rgb(13, 18, 32));
        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setLoadsImagesAutomatically(true);
        settings.setBuiltInZoomControls(false);
        settings.setDisplayZoomControls(false);
        settings.setMediaPlaybackRequiresUserGesture(true);
        settings.setCacheMode(WebSettings.LOAD_NO_CACHE);
        settings.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        settings.setUserAgentString(settings.getUserAgentString() + " LCTRemoteMobile/0.5");

        webView.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                Uri uri = request.getUrl();
                if ("http".equals(uri.getScheme()) || "https".equals(uri.getScheme())) return false;
                startActivity(new Intent(Intent.ACTION_VIEW, uri));
                return true;
            }
            @Override public void onReceivedError(WebView view, WebResourceRequest request, android.webkit.WebResourceError error) {
                if (request.isForMainFrame()) Toast.makeText(MainActivity.this, "Cannot reach the Windows host. Confirm the address, Wi-Fi and firewall.", Toast.LENGTH_LONG).show();
            }
        });
        webView.setWebChromeClient(new WebChromeClient() {
            @Override public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback, FileChooserParams params) {
                if (fileChooserCallback != null) fileChooserCallback.onReceiveValue(null);
                fileChooserCallback = callback;
                try { startActivityForResult(params.createIntent(), FILE_CHOOSER_REQUEST); }
                catch (ActivityNotFoundException e) { fileChooserCallback = null; Toast.makeText(MainActivity.this, "No file picker available", Toast.LENGTH_SHORT).show(); return false; }
                return true;
            }
        });
        setContentView(webView);
        webView.loadUrl(address);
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
            else { webView.destroy(); webView = null; showAddressScreen(); }
        } else super.onBackPressed();
    }

    @Override protected void onDestroy() {
        if (fileChooserCallback != null) fileChooserCallback.onReceiveValue(null);
        if (webView != null) webView.destroy();
        super.onDestroy();
    }
}
