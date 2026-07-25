package com.laconfianza.lctremote;

import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.RectF;
import android.util.AttributeSet;
import android.view.MotionEvent;
import android.view.ScaleGestureDetector;
import android.view.View;

public final class RemoteView extends View {
    public interface ControlSink {
        void onPointer(int x, int y, int button, boolean down);
        void onMouse(int x, int y, int button, boolean down, int wheel);
    }

    private final Paint bitmapPaint = new Paint(Paint.ANTI_ALIAS_FLAG | Paint.FILTER_BITMAP_FLAG);
    private final Paint overlayPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Paint textPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final RectF drawRect = new RectF();
    private final ScaleGestureDetector scaleDetector;

    private ControlSink sink;
    private Bitmap bitmap;
    private int remoteWidth = 1;
    private int remoteHeight = 1;
    private int hostCursorX;
    private int hostCursorY;
    private boolean hostCursorVisible;
    private int localCursorX;
    private int localCursorY;
    private boolean controlEnabled;
    private boolean trackpadMode;
    private float zoom = 1f;
    private float lastX;
    private float lastY;
    private float downX;
    private float downY;
    private long downAt;
    private long lastTapAt;
    private float twoFingerLastY;
    private boolean scaling;

    public RemoteView(Context context) {
        this(context, null);
    }

    public RemoteView(Context context, AttributeSet attrs) {
        super(context, attrs);
        setBackgroundColor(Color.rgb(5, 10, 19));
        setFocusable(true);
        setFocusableInTouchMode(true);
        textPaint.setTextSize(dp(12));
        textPaint.setColor(Color.WHITE);
        scaleDetector = new ScaleGestureDetector(context, new ScaleGestureDetector.SimpleOnScaleGestureListener() {
            @Override
            public boolean onScaleBegin(ScaleGestureDetector detector) {
                scaling = true;
                return true;
            }

            @Override
            public boolean onScale(ScaleGestureDetector detector) {
                zoom = clamp(zoom * detector.getScaleFactor(), 1f, 3f);
                invalidate();
                return true;
            }

            @Override
            public void onScaleEnd(ScaleGestureDetector detector) {
                scaling = false;
            }
        });
    }

    public void setControlSink(ControlSink sink) {
        this.sink = sink;
    }

    public void setFrame(Bitmap next, int width, int height) {
        Bitmap old = bitmap;
        bitmap = next;
        remoteWidth = Math.max(1, width);
        remoteHeight = Math.max(1, height);
        if (localCursorX == 0 && localCursorY == 0) {
            localCursorX = remoteWidth / 2;
            localCursorY = remoteHeight / 2;
        }
        invalidate();
        if (old != null && old != next && !old.isRecycled()) {
            old.recycle();
        }
    }

    public void setHostCursor(int x, int y) {
        hostCursorX = clamp(x, 0, remoteWidth - 1);
        hostCursorY = clamp(y, 0, remoteHeight - 1);
        hostCursorVisible = true;
        if (localCursorX == 0 && localCursorY == 0) {
            localCursorX = hostCursorX;
            localCursorY = hostCursorY;
        }
        invalidate();
    }

    public void setTrackpadMode(boolean enabled) {
        trackpadMode = enabled;
        zoom = 1f;
        invalidate();
    }

    public boolean isTrackpadMode() {
        return trackpadMode;
    }

    public void setControlEnabled(boolean enabled) {
        controlEnabled = enabled;
        invalidate();
    }

    public void clickButton(int button) {
        if (sink == null) return;
        int x = localCursorX;
        int y = localCursorY;
        sink.onPointer(x, y, button, true);
        if (controlEnabled) sink.onMouse(x, y, button, true, 0);
        postDelayed(() -> {
            if (sink == null) return;
            sink.onPointer(x, y, button, false);
            if (controlEnabled) sink.onMouse(x, y, button, false, 0);
        }, 55);
    }

    @Override
    protected void onDraw(Canvas canvas) {
        super.onDraw(canvas);
        if (bitmap == null || bitmap.isRecycled()) {
            textPaint.setTextAlign(Paint.Align.CENTER);
            textPaint.setTextSize(dp(16));
            textPaint.setColor(Color.rgb(165, 181, 205));
            canvas.drawText("Waiting for the encrypted desktop stream…", getWidth() / 2f, getHeight() / 2f, textPaint);
            return;
        }
        calculateDrawRect();
        canvas.drawBitmap(bitmap, null, drawRect, bitmapPaint);
        if (hostCursorVisible) drawHostCursor(canvas);
        if (trackpadMode) drawLocalCursor(canvas);
        drawModePill(canvas);
    }

    private void calculateDrawRect() {
        float viewW = getWidth();
        float viewH = getHeight();
        float fit = Math.min(viewW / bitmap.getWidth(), viewH / bitmap.getHeight());
        float width = bitmap.getWidth() * fit * zoom;
        float height = bitmap.getHeight() * fit * zoom;
        float left = (viewW - width) / 2f;
        float top = (viewH - height) / 2f;
        drawRect.set(left, top, left + width, top + height);
    }

    private void drawHostCursor(Canvas canvas) {
        float x = drawRect.left + hostCursorX * drawRect.width() / remoteWidth;
        float y = drawRect.top + hostCursorY * drawRect.height() / remoteHeight;
        Path path = new Path();
        path.moveTo(x, y);
        path.lineTo(x + dp(7), y + dp(20));
        path.lineTo(x + dp(12), y + dp(13));
        path.lineTo(x + dp(20), y + dp(15));
        path.close();
        overlayPaint.setStyle(Paint.Style.FILL);
        overlayPaint.setColor(Color.WHITE);
        canvas.drawPath(path, overlayPaint);
        overlayPaint.setStyle(Paint.Style.STROKE);
        overlayPaint.setStrokeWidth(dp(1));
        overlayPaint.setColor(Color.BLACK);
        canvas.drawPath(path, overlayPaint);
    }

    private void drawLocalCursor(Canvas canvas) {
        float x = drawRect.left + localCursorX * drawRect.width() / remoteWidth;
        float y = drawRect.top + localCursorY * drawRect.height() / remoteHeight;
        overlayPaint.setStyle(Paint.Style.FILL);
        overlayPaint.setColor(Color.rgb(51, 207, 255));
        canvas.drawCircle(x, y, dp(8), overlayPaint);
        overlayPaint.setStyle(Paint.Style.STROKE);
        overlayPaint.setStrokeWidth(dp(2));
        overlayPaint.setColor(Color.rgb(3, 25, 42));
        canvas.drawCircle(x, y, dp(8), overlayPaint);
        canvas.drawLine(x - dp(12), y, x + dp(12), y, overlayPaint);
        canvas.drawLine(x, y - dp(12), x, y + dp(12), overlayPaint);
    }

    private void drawModePill(Canvas canvas) {
        String text = trackpadMode ? "TRACKPAD · drag to move · two fingers to scroll" : "DIRECT TOUCH · pinch to zoom";
        textPaint.setTextSize(dp(11));
        textPaint.setTextAlign(Paint.Align.CENTER);
        float width = Math.min(getWidth() - dp(24), textPaint.measureText(text) + dp(30));
        RectF pill = new RectF((getWidth() - width) / 2f, getHeight() - dp(42), (getWidth() + width) / 2f, getHeight() - dp(12));
        overlayPaint.setStyle(Paint.Style.FILL);
        overlayPaint.setColor(Color.argb(220, 8, 18, 33));
        canvas.drawRoundRect(pill, dp(15), dp(15), overlayPaint);
        textPaint.setColor(Color.rgb(215, 233, 248));
        canvas.drawText(text, getWidth() / 2f, pill.centerY() + dp(4), textPaint);
    }

    @Override
    public boolean onTouchEvent(MotionEvent event) {
        scaleDetector.onTouchEvent(event);
        if (bitmap == null || sink == null) return true;
        int action = event.getActionMasked();
        if (event.getPointerCount() >= 2) {
            float avgY = (event.getY(0) + event.getY(1)) / 2f;
            if (action == MotionEvent.ACTION_POINTER_DOWN || action == MotionEvent.ACTION_DOWN) {
                twoFingerLastY = avgY;
            } else if (action == MotionEvent.ACTION_MOVE && !scaling) {
                float dy = avgY - twoFingerLastY;
                if (Math.abs(dy) >= dp(10)) {
                    int wheel = dy < 0 ? 120 : -120;
                    sink.onMouse(localCursorX, localCursorY, 0, false, wheel);
                    twoFingerLastY = avgY;
                }
            }
            return true;
        }
        switch (action) {
            case MotionEvent.ACTION_DOWN:
                requestFocus();
                downAt = System.currentTimeMillis();
                downX = lastX = event.getX();
                downY = lastY = event.getY();
                if (!trackpadMode && !scaling) {
                    int[] p = mapToRemote(event.getX(), event.getY());
                    updatePointer(p[0], p[1]);
                }
                return true;
            case MotionEvent.ACTION_MOVE:
                if (scaling) return true;
                if (trackpadMode) {
                    float dx = event.getX() - lastX;
                    float dy = event.getY() - lastY;
                    localCursorX = clamp(localCursorX + Math.round(dx * 1.8f * remoteWidth / Math.max(1f, getWidth())), 0, remoteWidth - 1);
                    localCursorY = clamp(localCursorY + Math.round(dy * 1.8f * remoteHeight / Math.max(1f, getHeight())), 0, remoteHeight - 1);
                    updatePointer(localCursorX, localCursorY);
                } else {
                    int[] p = mapToRemote(event.getX(), event.getY());
                    updatePointer(p[0], p[1]);
                }
                lastX = event.getX();
                lastY = event.getY();
                return true;
            case MotionEvent.ACTION_UP:
                if (scaling) return true;
                float distance = (float) Math.hypot(event.getX() - downX, event.getY() - downY);
                long duration = System.currentTimeMillis() - downAt;
                if (distance < dp(18)) {
                    if (!trackpadMode) {
                        int[] p = mapToRemote(event.getX(), event.getY());
                        updatePointer(p[0], p[1]);
                    }
                    if (duration >= 600) {
                        clickButton(2);
                    } else {
                        long now = System.currentTimeMillis();
                        clickButton(1);
                        if (now - lastTapAt < 330) postDelayed(() -> clickButton(1), 80);
                        lastTapAt = now;
                    }
                }
                return true;
            case MotionEvent.ACTION_CANCEL:
                return true;
            default:
                return true;
        }
    }

    private void updatePointer(int x, int y) {
        localCursorX = clamp(x, 0, remoteWidth - 1);
        localCursorY = clamp(y, 0, remoteHeight - 1);
        sink.onPointer(localCursorX, localCursorY, 0, false);
        if (controlEnabled) sink.onMouse(localCursorX, localCursorY, 0, false, 0);
        invalidate();
    }

    private int[] mapToRemote(float x, float y) {
        calculateDrawRect();
        float nx = (x - drawRect.left) / Math.max(1f, drawRect.width());
        float ny = (y - drawRect.top) / Math.max(1f, drawRect.height());
        return new int[]{clamp(Math.round(nx * remoteWidth), 0, remoteWidth - 1), clamp(Math.round(ny * remoteHeight), 0, remoteHeight - 1)};
    }

    @Override
    protected void onDetachedFromWindow() {
        super.onDetachedFromWindow();
        if (bitmap != null && !bitmap.isRecycled()) bitmap.recycle();
        bitmap = null;
    }

    private float dp(float value) {
        return value * getResources().getDisplayMetrics().density;
    }

    private static int clamp(int value, int min, int max) {
        return Math.max(min, Math.min(max, value));
    }

    private static float clamp(float value, float min, float max) {
        return Math.max(min, Math.min(max, value));
    }
}
