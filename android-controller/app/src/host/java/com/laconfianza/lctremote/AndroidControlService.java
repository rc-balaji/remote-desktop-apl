package com.laconfianza.lctremote;

import android.accessibilityservice.AccessibilityService;
import android.accessibilityservice.GestureDescription;
import android.graphics.Path;
import android.os.Bundle;
import android.text.TextUtils;
import android.view.accessibility.AccessibilityEvent;
import android.view.accessibility.AccessibilityNodeInfo;

public final class AndroidControlService extends AccessibilityService {
    private static volatile AndroidControlService instance;

    @Override
    protected void onServiceConnected() {
        super.onServiceConnected();
        instance = this;
    }

    @Override
    public void onAccessibilityEvent(AccessibilityEvent event) { }

    @Override
    public void onInterrupt() { }

    @Override
    public boolean onUnbind(android.content.Intent intent) {
        if (instance == this) instance = null;
        return super.onUnbind(intent);
    }

    @Override
    public void onDestroy() {
        if (instance == this) instance = null;
        super.onDestroy();
    }

    public static boolean isConnected() {
        return instance != null;
    }

    public static boolean tap(float normalizedX, float normalizedY, int width, int height) {
        AndroidControlService service = instance;
        if (service == null) return false;
        float x = clamp(normalizedX) * Math.max(1, width - 1);
        float y = clamp(normalizedY) * Math.max(1, height - 1);
        Path path = new Path();
        path.moveTo(x, y);
        GestureDescription gesture = new GestureDescription.Builder()
            .addStroke(new GestureDescription.StrokeDescription(path, 0, 70))
            .build();
        return service.dispatchGesture(gesture, null, null);
    }

    public static boolean swipe(float x1, float y1, float x2, float y2, long duration, int width, int height) {
        AndroidControlService service = instance;
        if (service == null) return false;
        Path path = new Path();
        path.moveTo(clamp(x1) * Math.max(1, width - 1), clamp(y1) * Math.max(1, height - 1));
        path.lineTo(clamp(x2) * Math.max(1, width - 1), clamp(y2) * Math.max(1, height - 1));
        GestureDescription gesture = new GestureDescription.Builder()
            .addStroke(new GestureDescription.StrokeDescription(path, 0, Math.max(80, Math.min(duration, 2000))))
            .build();
        return service.dispatchGesture(gesture, null, null);
    }

    public static boolean globalBack() {
        AndroidControlService service = instance;
        return service != null && service.performGlobalAction(GLOBAL_ACTION_BACK);
    }

    public static boolean globalHome() {
        AndroidControlService service = instance;
        return service != null && service.performGlobalAction(GLOBAL_ACTION_HOME);
    }

    public static boolean setText(String text) {
        AndroidControlService service = instance;
        if (service == null) return false;
        AccessibilityNodeInfo root = service.getRootInActiveWindow();
        if (root == null) return false;
        AccessibilityNodeInfo focused = root.findFocus(AccessibilityNodeInfo.FOCUS_INPUT);
        if (focused == null || !focused.isEditable()) return false;
        Bundle args = new Bundle();
        args.putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, text == null ? "" : text);
        boolean result = focused.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args);
        focused.recycle();
        root.recycle();
        return result;
    }

    public static boolean appendText(String text) {
        AndroidControlService service = instance;
        if (service == null) return false;
        AccessibilityNodeInfo root = service.getRootInActiveWindow();
        if (root == null) return false;
        AccessibilityNodeInfo focused = root.findFocus(AccessibilityNodeInfo.FOCUS_INPUT);
        if (focused == null || !focused.isEditable()) return false;
        CharSequence current = focused.getText();
        String next = (current == null ? "" : current.toString()) + (text == null ? "" : text);
        Bundle args = new Bundle();
        args.putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, next);
        boolean result = focused.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args);
        focused.recycle();
        root.recycle();
        return result;
    }

    public static boolean backspace() {
        AndroidControlService service = instance;
        if (service == null) return false;
        AccessibilityNodeInfo root = service.getRootInActiveWindow();
        if (root == null) return false;
        AccessibilityNodeInfo focused = root.findFocus(AccessibilityNodeInfo.FOCUS_INPUT);
        if (focused == null || !focused.isEditable()) return false;
        CharSequence current = focused.getText();
        String value = current == null ? "" : current.toString();
        String next = TextUtils.isEmpty(value) ? "" : value.substring(0, value.length() - 1);
        Bundle args = new Bundle();
        args.putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, next);
        boolean result = focused.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args);
        focused.recycle();
        root.recycle();
        return result;
    }

    private static float clamp(float value) {
        if (value < 0f) return 0f;
        if (value > 1f) return 1f;
        return value;
    }
}
