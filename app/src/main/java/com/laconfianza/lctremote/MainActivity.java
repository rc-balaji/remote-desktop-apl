package com.laconfianza.lctremote;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.database.Cursor;
import android.graphics.Bitmap;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Bundle;
import android.provider.OpenableColumns;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowManager;
import android.view.inputmethod.InputMethodManager;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.HorizontalScrollView;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import java.io.InputStream;

public final class MainActivity extends Activity implements NetworkClient.Listener, RemoteView.ControlSink {
    private static final int PICK_FILE = 7701;

    private final int bg = Color.rgb(6, 14, 26);
    private final int panel = Color.rgb(13, 27, 47);
    private final int panel2 = Color.rgb(18, 36, 61);
    private final int primary = Color.rgb(47, 124, 246);
    private final int cyan = Color.rgb(54, 206, 255);
    private final int text = Color.rgb(240, 246, 255);
    private final int muted = Color.rgb(150, 170, 199);
    private final int danger = Color.rgb(238, 79, 93);

    private NetworkClient client;
    private FrameLayout root;
    private TextView statusText;
    private EditText addressInput;
    private EditText pinInput;
    private RemoteView remoteView;
    private RemoteKeyboardEditText keyboardCapture;
    private TextView latencyText;
    private TextView permissionText;
    private Button modeButton;
    private Button qualityButton;
    private boolean controlAllowed;
    private boolean clipboardAllowed;
    private boolean filesAllowed;
    private int quality = 1;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        getWindow().setStatusBarColor(bg);
        getWindow().setNavigationBarColor(bg);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        client = new NetworkClient(this);
        root = new FrameLayout(this);
        root.setBackgroundColor(bg);
        setContentView(root);
        showHome();
    }

    private void showHome() {
        root.removeAllViews();
        ScrollView scroll = new ScrollView(this);
        scroll.setFillViewport(true);
        LinearLayout page = vertical();
        page.setPadding(dp(20), dp(18), dp(20), dp(30));
        scroll.addView(page, matchWrap());
        root.addView(scroll, matchMatch());

        LinearLayout brandRow = horizontal();
        brandRow.setGravity(Gravity.CENTER_VERTICAL);
        TextView mark = label("L", 22, Color.rgb(3, 18, 33), true);
        mark.setGravity(Gravity.CENTER);
        mark.setBackground(round(cyan, 15, cyan, 0));
        brandRow.addView(mark, new LinearLayout.LayoutParams(dp(48), dp(48)));
        LinearLayout brandWords = vertical();
        brandWords.setPadding(dp(12), 0, 0, 0);
        brandWords.addView(label("LCT Remote Mobile", 20, text, true));
        brandWords.addView(label("SECURE ANDROID CONTROLLER · v0.4", 10, cyan, true));
        brandRow.addView(brandWords, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        page.addView(brandRow);

        TextView headline = label("Your Windows desktop, controlled naturally from your phone.", 27, text, true);
        headline.setPadding(0, dp(32), 0, dp(8));
        page.addView(headline);
        TextView sub = label("Direct touch, laptop-style trackpad, keyboard, quick keys, clipboard, file upload and adaptive encrypted screen streaming.", 15, muted, false);
        sub.setLineSpacing(0, 1.25f);
        page.addView(sub);

        LinearLayout card = vertical();
        card.setPadding(dp(18), dp(18), dp(18), dp(18));
        card.setBackground(round(panel, 20, Color.rgb(39, 62, 91), 1));
        LinearLayout.LayoutParams cardParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        cardParams.topMargin = dp(26);
        page.addView(card, cardParams);

        card.addView(label("Connect to a Windows host", 19, text, true));
        TextView hint = label("Start receiving in LCT Remote Assist v0.4. Paste the desktop address shown there; this app automatically uses its mobile gateway port.", 13, muted, false);
        hint.setPadding(0, dp(6), 0, dp(16));
        hint.setLineSpacing(0, 1.2f);
        card.addView(hint);

        card.addView(fieldLabel("DIRECT ADDRESS"));
        addressInput = input("192.168.1.25:45900", false);
        card.addView(addressInput, fieldParams());

        card.addView(fieldLabel("ONE-TIME PIN"));
        pinInput = input("6-digit PIN", true);
        pinInput.setInputType(InputType.TYPE_CLASS_NUMBER | InputType.TYPE_NUMBER_VARIATION_PASSWORD);
        card.addView(pinInput, fieldParams());

        Button connect = actionButton("Connect securely", primary, Color.WHITE);
        LinearLayout.LayoutParams connectParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(54));
        connectParams.topMargin = dp(10);
        card.addView(connect, connectParams);
        connect.setOnClickListener(v -> {
            String address = addressInput.getText().toString().trim();
            String pin = pinInput.getText().toString().trim();
            if (address.isEmpty()) {
                toast("Enter the Windows host address");
                return;
            }
            if (pin.length() != 6) {
                toast("Enter the six-digit one-time PIN");
                return;
            }
            connect.setEnabled(false);
            client.connect(address, pin);
        });

        statusText = label("Ready", 13, muted, false);
        statusText.setGravity(Gravity.CENTER);
        statusText.setPadding(0, dp(14), 0, 0);
        card.addView(statusText);

        LinearLayout trust = vertical();
        trust.setPadding(dp(18), dp(16), dp(18), dp(16));
        trust.setBackground(round(Color.rgb(9, 23, 40), 18, Color.rgb(27, 55, 80), 1));
        LinearLayout.LayoutParams trustParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        trustParams.topMargin = dp(18);
        page.addView(trust, trustParams);
        trust.addView(label("VISIBLE CONSENT BY DESIGN", 11, cyan, true));
        TextView security = label("The Windows user must approve every mobile session. Mouse, keyboard, clipboard and files remain controlled by host-side permission switches. There is no hidden or unattended mode in this release.", 13, muted, false);
        security.setPadding(0, dp(7), 0, 0);
        security.setLineSpacing(0, 1.2f);
        trust.addView(security);
    }

    private void showViewer(int width, int height, String version) {
        root.removeAllViews();
        LinearLayout page = vertical();
        root.addView(page, matchMatch());

        LinearLayout top = horizontal();
        top.setGravity(Gravity.CENTER_VERTICAL);
        top.setPadding(dp(10), dp(8), dp(10), dp(8));
        top.setBackgroundColor(Color.rgb(8, 20, 35));
        Button back = compactButton("Disconnect", danger);
        top.addView(back, new LinearLayout.LayoutParams(dp(112), dp(42)));
        back.setOnClickListener(v -> client.disconnect("Disconnected from Android"));

        LinearLayout center = vertical();
        center.setPadding(dp(10), 0, dp(8), 0);
        TextView title = label("Remote desktop", 15, text, true);
        TextView host = label(version + " · " + width + "×" + height, 10, muted, false);
        center.addView(title);
        center.addView(host);
        top.addView(center, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));

        latencyText = label("— ms", 11, cyan, true);
        latencyText.setGravity(Gravity.CENTER);
        top.addView(latencyText, new LinearLayout.LayoutParams(dp(62), dp(42)));
        page.addView(top, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(58)));

        LinearLayout commandBar = horizontal();
        commandBar.setPadding(dp(8), dp(7), dp(8), dp(7));
        commandBar.setGravity(Gravity.CENTER_VERTICAL);
        commandBar.setBackgroundColor(panel);
        modeButton = compactButton("Direct touch", primary);
        qualityButton = compactButton("Balanced", panel2);
        Button keyboard = compactButton("Keyboard", panel2);
        Button clipboard = compactButton("Clipboard", panel2);
        Button file = compactButton("Send file", panel2);
        addToolbarButton(commandBar, modeButton, 110);
        addToolbarButton(commandBar, qualityButton, 92);
        addToolbarButton(commandBar, keyboard, 92);
        addToolbarButton(commandBar, clipboard, 92);
        addToolbarButton(commandBar, file, 86);
        HorizontalScrollView toolbarScroll = new HorizontalScrollView(this);
        toolbarScroll.setHorizontalScrollBarEnabled(false);
        toolbarScroll.addView(commandBar, new ViewGroup.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.MATCH_PARENT));
        page.addView(toolbarScroll, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(58)));

        remoteView = new RemoteView(this);
        remoteView.setControlSink(this);
        remoteView.setControlEnabled(controlAllowed);
        page.addView(remoteView, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));

        permissionText = label(permissionSummary(), 11, muted, false);
        permissionText.setGravity(Gravity.CENTER);
        permissionText.setBackgroundColor(Color.rgb(8, 18, 32));
        page.addView(permissionText, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(28)));

        HorizontalScrollView keysScroll = new HorizontalScrollView(this);
        keysScroll.setHorizontalScrollBarEnabled(false);
        LinearLayout keys = horizontal();
        keys.setGravity(Gravity.CENTER_VERTICAL);
        keys.setPadding(dp(8), dp(8), dp(8), dp(10));
        keys.setBackgroundColor(Color.rgb(8, 18, 32));
        Button left = quickKey("Left click");
        Button right = quickKey("Right click");
        Button space = quickKey("Space");
        Button enter = quickKey("Enter");
        Button backspace = quickKey("⌫");
        Button esc = quickKey("Esc");
        addKey(keys, left, 94);
        addKey(keys, right, 94);
        addKey(keys, space, 86);
        addKey(keys, enter, 78);
        addKey(keys, backspace, 62);
        addKey(keys, esc, 62);
        keysScroll.addView(keys, new ViewGroup.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.MATCH_PARENT));
        page.addView(keysScroll, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(62)));

        keyboardCapture = new RemoteKeyboardEditText(this);
        keyboardCapture.setBackgroundColor(Color.TRANSPARENT);
        keyboardCapture.setTextColor(Color.TRANSPARENT);
        keyboardCapture.setCursorVisible(false);
        keyboardCapture.setKeyboardListener(new RemoteKeyboardEditText.KeyboardListener() {
            @Override
            public void onText(String value) {
                client.sendText(value);
            }

            @Override
            public void onKey(int virtualKey) {
                sendVirtualKey(virtualKey);
            }
        });
        FrameLayout.LayoutParams hiddenParams = new FrameLayout.LayoutParams(dp(2), dp(2));
        hiddenParams.gravity = Gravity.BOTTOM | Gravity.END;
        root.addView(keyboardCapture, hiddenParams);

        modeButton.setOnClickListener(v -> {
            boolean next = !remoteView.isTrackpadMode();
            remoteView.setTrackpadMode(next);
            modeButton.setText(next ? "Trackpad" : "Direct touch");
            modeButton.setBackground(round(next ? cyan : primary, 13, Color.TRANSPARENT, 0));
            modeButton.setTextColor(next ? Color.rgb(3, 23, 38) : Color.WHITE);
        });
        qualityButton.setOnClickListener(v -> {
            quality = (quality + 1) % 3;
            client.setQuality(quality);
            qualityButton.setText(quality == 0 ? "Data saver" : quality == 1 ? "Balanced" : "High detail");
        });
        keyboard.setOnClickListener(v -> openKeyboard());
        clipboard.setOnClickListener(v -> showClipboardDialog());
        file.setOnClickListener(v -> chooseFile());
        left.setOnClickListener(v -> remoteView.clickButton(1));
        right.setOnClickListener(v -> remoteView.clickButton(2));
        space.setOnClickListener(v -> sendVirtualKey(32));
        enter.setOnClickListener(v -> sendVirtualKey(13));
        backspace.setOnClickListener(v -> sendVirtualKey(8));
        esc.setOnClickListener(v -> sendVirtualKey(27));
    }

    private void openKeyboard() {
        if (!controlAllowed) {
            toast("Keyboard control is disabled by the Windows host");
            return;
        }
        keyboardCapture.requestFocus();
        InputMethodManager imm = (InputMethodManager) getSystemService(INPUT_METHOD_SERVICE);
        imm.showSoftInput(keyboardCapture, InputMethodManager.SHOW_IMPLICIT);
    }

    private void showClipboardDialog() {
        if (!clipboardAllowed) {
            toast("Clipboard access is disabled by the Windows host");
            return;
        }
        EditText edit = input("Text to place on the Windows clipboard", false);
        ClipboardManager manager = (ClipboardManager) getSystemService(CLIPBOARD_SERVICE);
        if (manager.hasPrimaryClip() && manager.getPrimaryClip() != null && manager.getPrimaryClip().getItemCount() > 0) {
            CharSequence current = manager.getPrimaryClip().getItemAt(0).coerceToText(this);
            edit.setText(current);
        }
        LinearLayout box = vertical();
        box.setPadding(dp(18), dp(8), dp(18), 0);
        box.addView(edit, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(120)));
        new AlertDialog.Builder(this)
                .setTitle("Clipboard bridge")
                .setView(box)
                .setPositiveButton("Send to Windows", (d, w) -> client.setClipboard(edit.getText().toString()))
                .setNeutralButton("Get from Windows", (d, w) -> client.requestClipboard())
                .setNegativeButton("Cancel", null)
                .show();
    }

    private void chooseFile() {
        if (!filesAllowed) {
            toast("File transfer is disabled by the Windows host");
            return;
        }
        Intent intent = new Intent(Intent.ACTION_OPEN_DOCUMENT);
        intent.addCategory(Intent.CATEGORY_OPENABLE);
        intent.setType("*/*");
        startActivityForResult(intent, PICK_FILE);
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode != PICK_FILE || resultCode != RESULT_OK || data == null || data.getData() == null) return;
        Uri uri = data.getData();
        String name = "mobile-upload.bin";
        long size = -1;
        try (Cursor cursor = getContentResolver().query(uri, new String[]{OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE}, null, null, null)) {
            if (cursor != null && cursor.moveToFirst()) {
                int nameIndex = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME);
                int sizeIndex = cursor.getColumnIndex(OpenableColumns.SIZE);
                if (nameIndex >= 0) name = cursor.getString(nameIndex);
                if (sizeIndex >= 0 && !cursor.isNull(sizeIndex)) size = cursor.getLong(sizeIndex);
            }
        }
        if (size < 0) {
            toast("This file provider did not expose the file size");
            return;
        }
        try {
            InputStream stream = getContentResolver().openInputStream(uri);
            if (stream == null) throw new IllegalStateException("Cannot open selected file");
            String finalName = name;
            client.uploadFile(name, size, stream,
                    () -> toast("Uploaded " + finalName),
                    error -> toast("Upload failed: " + error));
            toast("Uploading " + name + "…");
        } catch (Exception e) {
            toast("Cannot open selected file");
        }
    }

    private void sendVirtualKey(int key) {
        if (!controlAllowed) {
            toast("Keyboard control is disabled by the Windows host");
            return;
        }
        client.sendKey(key, true);
        root.postDelayed(() -> client.sendKey(key, false), 45);
    }

    @Override
    public void onPointer(int x, int y, int button, boolean down) {
        client.sendPointer(x, y, button, down);
    }

    @Override
    public void onMouse(int x, int y, int button, boolean down, int wheel) {
        if (controlAllowed) client.sendMouse(x, y, button, down, wheel);
    }

    @Override
    public void onStatus(String status) {
        if (statusText != null) statusText.setText(status);
    }

    @Override
    public void onConnected(int width, int height, boolean control, boolean clipboard, boolean files, String version) {
        controlAllowed = control;
        clipboardAllowed = clipboard;
        filesAllowed = files;
        showViewer(width, height, version);
    }

    @Override
    public void onFrame(Bitmap bitmap, int remoteWidth, int remoteHeight) {
        if (remoteView != null) remoteView.setFrame(bitmap, remoteWidth, remoteHeight);
        else if (!bitmap.isRecycled()) bitmap.recycle();
    }

    @Override
    public void onHostCursor(int x, int y) {
        if (remoteView != null) remoteView.setHostCursor(x, y);
    }

    @Override
    public void onCapabilities(boolean control, boolean clipboard, boolean files) {
        controlAllowed = control;
        clipboardAllowed = clipboard;
        filesAllowed = files;
        if (remoteView != null) remoteView.setControlEnabled(control);
        if (permissionText != null) permissionText.setText(permissionSummary());
        toast("Host permissions updated");
    }

    @Override
    public void onClipboard(String value) {
        ClipboardManager manager = (ClipboardManager) getSystemService(CLIPBOARD_SERVICE);
        manager.setPrimaryClip(ClipData.newPlainText("Windows clipboard", value));
        toast("Windows clipboard copied to this phone");
    }

    @Override
    public void onLatency(long milliseconds) {
        if (latencyText != null) latencyText.setText(milliseconds + " ms");
    }

    @Override
    public void onDisconnected(String reason) {
        toast(reason);
        showHome();
        if (statusText != null) statusText.setText(reason);
    }

    @Override
    public void onBackPressed() {
        if (client != null && client.isConnected()) {
            new AlertDialog.Builder(this)
                    .setTitle("Disconnect session?")
                    .setMessage("The visible remote-control session will end.")
                    .setPositiveButton("Disconnect", (d, w) -> client.disconnect("Disconnected from Android"))
                    .setNegativeButton("Stay connected", null)
                    .show();
        } else {
            super.onBackPressed();
        }
    }

    @Override
    protected void onDestroy() {
        if (client != null && client.isConnected()) client.disconnect("Android app closed");
        super.onDestroy();
    }

    private String permissionSummary() {
        return "Host permissions  ·  Control " + state(controlAllowed) + "  ·  Clipboard " + state(clipboardAllowed) + "  ·  Files " + state(filesAllowed);
    }

    private String state(boolean enabled) {
        return enabled ? "ON" : "OFF";
    }

    private LinearLayout vertical() {
        LinearLayout l = new LinearLayout(this);
        l.setOrientation(LinearLayout.VERTICAL);
        return l;
    }

    private LinearLayout horizontal() {
        LinearLayout l = new LinearLayout(this);
        l.setOrientation(LinearLayout.HORIZONTAL);
        return l;
    }

    private TextView label(String value, int sp, int color, boolean bold) {
        TextView v = new TextView(this);
        v.setText(value);
        v.setTextSize(sp);
        v.setTextColor(color);
        v.setTypeface(Typeface.create("sans", bold ? Typeface.BOLD : Typeface.NORMAL));
        return v;
    }

    private TextView fieldLabel(String value) {
        TextView v = label(value, 10, cyan, true);
        v.setPadding(0, dp(8), 0, dp(7));
        return v;
    }

    private EditText input(String hint, boolean password) {
        EditText edit = new EditText(this);
        edit.setHint(hint);
        edit.setHintTextColor(Color.rgb(108, 130, 158));
        edit.setTextColor(text);
        edit.setTextSize(16);
        edit.setSingleLine(true);
        edit.setPadding(dp(14), 0, dp(14), 0);
        edit.setBackground(round(Color.rgb(8, 20, 36), 13, Color.rgb(42, 70, 104), 1));
        return edit;
    }

    private LinearLayout.LayoutParams fieldParams() {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(52));
        p.bottomMargin = dp(5);
        return p;
    }

    private Button actionButton(String value, int color, int textColor) {
        Button b = new Button(this);
        b.setAllCaps(false);
        b.setText(value);
        b.setTextSize(15);
        b.setTypeface(Typeface.DEFAULT, Typeface.BOLD);
        b.setTextColor(textColor);
        b.setBackground(round(color, 14, Color.TRANSPARENT, 0));
        b.setStateListAnimator(null);
        return b;
    }

    private Button compactButton(String value, int color) {
        Button b = actionButton(value, color, Color.WHITE);
        b.setTextSize(12);
        b.setPadding(dp(8), 0, dp(8), 0);
        return b;
    }

    private Button quickKey(String value) {
        Button b = actionButton(value, panel2, text);
        b.setTextSize(12);
        b.setPadding(dp(7), 0, dp(7), 0);
        return b;
    }

    private void addToolbarButton(LinearLayout row, Button b, int widthDp) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(dp(widthDp), dp(42));
        p.rightMargin = dp(7);
        row.addView(b, p);
    }

    private void addKey(LinearLayout row, Button b, int widthDp) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(dp(widthDp), dp(44));
        p.rightMargin = dp(7);
        row.addView(b, p);
    }

    private GradientDrawable round(int fill, int radiusDp, int strokeColor, int strokeDp) {
        GradientDrawable drawable = new GradientDrawable();
        drawable.setColor(fill);
        drawable.setCornerRadius(dp(radiusDp));
        if (strokeDp > 0) drawable.setStroke(dp(strokeDp), strokeColor);
        return drawable;
    }

    private LinearLayout.LayoutParams matchWrap() {
        return new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
    }

    private FrameLayout.LayoutParams matchMatch() {
        return new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT);
    }

    private int dp(float value) {
        return Math.round(value * getResources().getDisplayMetrics().density);
    }

    private void toast(String value) {
        Toast.makeText(this, value, Toast.LENGTH_SHORT).show();
    }
}
