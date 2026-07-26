# Single Git repository layout

This repository contains both products:

- `cmd/lctremote` — Windows host/controller engine and desktop browser shell.
- `android-controller` — Android controller application.

Use the root workflow:

`Actions → Build Windows and Android → Run workflow`

It publishes two artifacts:

- `LCTRemoteAssist-v0.8.1-Windows`
- `LCTRemoteMobile-v0.8.1-debug-apk`

The Android v0.8.1 source includes the ZXing QR compile correction:

```java
integrator.setDesiredBarcodeFormats(BarcodeFormat.QR_CODE.name());
```
