# LCT Remote Assist v0.8.1 Pairing RC

A consent-first LAN/VPN remote-support release for Windows-to-Windows and Android-to-Windows sessions.

## New in v0.8.1

- QR pairing from the Windows Receive page.
- ZXing Android QR scanner compile fix for `4.3.0`.
- Android QR scanner and pairing deep links.
- Scrollable mobile pre-session page with safe-area handling.
- Direct-touch tap/drag/right-click accuracy improvements.
- Expiring one-time PIN remains mandatory, followed by visible Windows approval.

## Run

1. Start the Windows EXE.
2. Open Receive and click Start receiving.
3. In the Android app, select Scan pairing QR.
4. Confirm the detected Windows device.
5. Approve the native request on Windows.

## Network boundary

This evaluation release is for the same trusted LAN or a trusted VPN. Do not expose the listening port directly to the public internet.

## Android APK

Push this complete repository to GitHub and run the root `Build Windows and Android` workflow. Download the `LCTRemoteMobile-v0.8.1-debug-apk` artifact and extract `app-debug.apk`.

## Reverse mobile control

The Android application is a controller in v0.8; it is not an Android host. PC-to-Android control requires a separate, explicitly consented Android Host implementation.
