# LCT Remote Mobile v0.8

Android controller companion for LCT Remote Assist Collaborative v0.8.

## Mobile UX

- Native premium connection screen with paste and recent address
- Direct touch mapped to the actual rendered desktop
- Pointer and Control modes
- Separate labelled participant cursor
- Trackpad mode
- Tap, double-tap, drag, long-press right click
- Two-finger scrolling
- Pinch zoom and fit-to-screen
- Keyboard, Space, Enter, Backspace, Escape
- Clipboard and file upload
- Haptic feedback and full-screen session support

## Build APK

Push the project to GitHub and run:

```text
Actions → Build Android Controller APK → Run workflow
```

Download:

```text
LCTRemoteMobile-v0.8.1-debug-apk/app-debug.apk
```

This LAN/VPN build uses cleartext HTTP and must not be exposed directly to the public internet.


## QR pairing
Use **Scan pairing QR** on the opening screen. The QR shown by the Windows Receive page contains the LAN address, expiring one-time PIN, device ID, and expiry time. A visible Windows approval prompt is still required.

## Direction of control
This Android application is a **controller for a Windows host**. It does not expose the Android device as a remotely controlled host in v0.8.


## v0.8.1 build fix

The QR scanner now requests only `BarcodeFormat.QR_CODE` using the API available in ZXing Android Embedded 4.3.0. This replaces the invalid `IntentIntegrator.QR_CODE_TYPES` reference that caused `compileDebugJavaWithJavac` to fail.
