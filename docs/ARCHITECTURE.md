# Architecture — v0.9.2 Controller Only

## Windows boundary

The Windows executable runs a background Go engine and opens the local dashboard in an Edge/Chrome app window. The browser renderer owns layout and canvas rendering; the Go engine owns receiving state, consent, screen capture, input, sessions, clipboard, files, and pairing credentials.

## Supported session directions

- Windows receiver ← Windows controller.
- Windows receiver ← Android controller.

Android never acts as a receiver.

## Pairing flow

1. The Windows user manually starts receiving.
2. The engine generates an eight-digit PIN with a five-minute expiry.
3. Windows shows the LAN address and expiring QR.
4. A Windows controller scans/enters the details, or Android scans the Windows QR.
5. Windows shows final native approval.
6. The session starts in Pointer mode.
7. Control, clipboard, and file capabilities remain governed by host toggles.

## Windows QR

QR generation remains inside the Windows executable. A successful connection, receiving restart, or PIN expiry invalidates the previous invitation.

## Android controller

The Android app has one launcher activity and one package. It uses Google Code Scanner to read a Windows pairing QR, then opens the controller interface in a WebView. It does not declare camera permission because scanning is delegated to Google Play services.

There is no Android-host service, phone-screen capture, accessibility interaction service, QR generator, or unattended mode.

## Frame pipeline

- Capture and JPEG encoding happen in a worker.
- Only the newest frame is retained.
- Controllers long-poll by frame sequence.
- Static frames are suppressed.
- Historical frame backlog is not accumulated.
