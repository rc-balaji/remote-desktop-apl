# Architecture — v0.8 Pairing RC

## Desktop boundary

The Windows executable runs a background engine and opens the local host dashboard in an Edge/Chrome app window. The browser renderer owns layout and canvas rendering; the Go engine owns receiving state, consent, capture, input, sessions, clipboard, files and pairing credentials.

No network write, JPEG decode, QR generation or screen capture runs on a Win32 UI message loop.

## Session flow

1. The host manually starts receiving.
2. The engine generates an eight-digit PIN with a five-minute expiry.
3. The Receive page shows the direct LAN address and a QR containing address, PIN, expiry and device ID.
4. A controller enters the credentials or scans the QR.
5. Windows shows a native approval request.
6. The approved session begins in Pointer mode.
7. Control, clipboard and file capabilities remain governed by host toggles.

## QR pairing

The QR generator is compiled into the Go executable and uses a bounded QR Code Model 2 profile. It does not fetch scripts or images from a third-party server. Old QR codes stop working when the PIN expires, receiving is restarted, or a successful connection rotates the PIN.

## Frame pipeline

- Capture and JPEG encoding happen in a worker.
- Only the newest frame is retained.
- Controllers long-poll by frame sequence.
- Static frames are suppressed.
- No historical frame backlog is accumulated.

## Android controller

The Android shell provides native address/QR onboarding and hosts the controller web interface in a WebView. Active sessions use immersive mode; onboarding uses fitted system bars and a scrollable safe-area layout.

The Android app is controller-only in v0.8. Android hosting is intentionally separated because it requires MediaProjection capture consent and an explicitly enabled accessibility interaction service.
