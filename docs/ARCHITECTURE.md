# Architecture — v0.5 BrowserShell

## Stability boundary

The old builds combined custom Win32 painting, layout, networking and media work in one process/message loop. v0.5 deliberately removes that UI implementation.

### Process responsibilities

**Browser UI process**
- Layout, typography, controls and canvas rendering
- Copy/paste interactions
- Mobile touch gestures and keyboard UI
- Long-polling for the newest frame

**Headless Windows engine**
- Host state and one-time PIN
- Windows approval dialog
- Screen capture and JPEG encoding worker
- Input injection worker endpoints
- Clipboard and file receiving
- Session expiry, rate limiting and audit log

A browser renderer crash or slow JavaScript task does not block the capture engine. A slow capture does not block browser input handling.

## Frame pipeline

1. Capture worker checks whether an approved session exists.
2. Desktop is captured in a reusable GDI buffer.
3. A sampled hash suppresses unchanged screens.
4. Changed screens are encoded at a bounded width and quality.
5. Only the newest `Frame` is retained by `FrameHub`.
6. Each browser requests `after=<last-sequence>` and receives only a newer frame.
7. No historical frame queue exists, so latency cannot accumulate into a multi-second backlog.

This is still JPEG/GDI rather than the final hardware-video architecture. The next production media engine should use Windows Graphics Capture/Desktop Duplication, Media Foundation H.264/AV1 and QUIC/WebRTC.

## Consent and safety

- Receiving is off by default.
- A PIN changes every time receiving starts.
- Every connection displays a native Windows Yes/No prompt.
- Control, clipboard and file receiving can be revoked live.
- Sessions expire after inactivity.
- No service, startup task, stealth mode or unattended password is installed.
