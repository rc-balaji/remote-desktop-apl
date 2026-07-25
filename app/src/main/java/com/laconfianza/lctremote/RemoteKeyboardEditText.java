package com.laconfianza.lctremote;

import android.content.Context;
import android.util.AttributeSet;
import android.view.KeyEvent;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputConnection;
import android.view.inputmethod.InputConnectionWrapper;
import android.widget.EditText;

public final class RemoteKeyboardEditText extends EditText {
    public interface KeyboardListener {
        void onText(String text);
        void onKey(int virtualKey);
    }

    private KeyboardListener listener;

    public RemoteKeyboardEditText(Context context) {
        super(context);
        init();
    }

    public RemoteKeyboardEditText(Context context, AttributeSet attrs) {
        super(context, attrs);
        init();
    }

    private void init() {
        setSingleLine(false);
        setImeOptions(EditorInfo.IME_FLAG_NO_EXTRACT_UI | EditorInfo.IME_ACTION_NONE);
        setInputType(android.text.InputType.TYPE_CLASS_TEXT | android.text.InputType.TYPE_TEXT_FLAG_MULTI_LINE | android.text.InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS);
    }

    public void setKeyboardListener(KeyboardListener listener) {
        this.listener = listener;
    }

    @Override
    public InputConnection onCreateInputConnection(EditorInfo outAttrs) {
        InputConnection base = super.onCreateInputConnection(outAttrs);
        return new InputConnectionWrapper(base, true) {
            @Override
            public boolean commitText(CharSequence text, int newCursorPosition) {
                if (listener != null && text != null && text.length() > 0) {
                    listener.onText(text.toString());
                }
                return true;
            }

            @Override
            public boolean setComposingText(CharSequence text, int newCursorPosition) {
                return true;
            }

            @Override
            public boolean finishComposingText() {
                return true;
            }

            @Override
            public boolean deleteSurroundingText(int beforeLength, int afterLength) {
                if (listener != null && beforeLength > 0) listener.onKey(8);
                return true;
            }

            @Override
            public boolean sendKeyEvent(KeyEvent event) {
                if (event.getAction() == KeyEvent.ACTION_DOWN && listener != null) {
                    if (event.getKeyCode() == KeyEvent.KEYCODE_DEL) listener.onKey(8);
                    else if (event.getKeyCode() == KeyEvent.KEYCODE_ENTER) listener.onKey(13);
                    else if (event.getUnicodeChar() > 0) listener.onText(String.valueOf((char) event.getUnicodeChar()));
                }
                return true;
            }

            @Override
            public boolean performEditorAction(int editorAction) {
                if (listener != null) listener.onKey(13);
                return true;
            }
        };
    }
}
