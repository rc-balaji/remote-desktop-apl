# LCT Remote Assist v0.8.1 Pairing RC

## Android build correction

- Replaced the unavailable `IntentIntegrator.QR_CODE_TYPES` symbol.
- QR-only scanning now uses `BarcodeFormat.QR_CODE.name()`, supported by ZXing Android Embedded 4.3.0.
- Android version updated to 0.8.1 / versionCode 9.
- The root GitHub Actions workflow builds Windows and Android from the same repository.

## Mobile layout reliability

- The pre-session controller page is now a real vertical scroll surface.
- Content respects Android status/navigation bars and display cut-outs.
- The connection button and error state have bottom safe-area spacing.
- The active remote session remains fullscreen and uses a fixed control dock.

## QR pairing

- The Windows Receive page generates a local QR code without a CDN or internet dependency.
- The QR carries the LAN address, current 8-digit one-time PIN, device ID, protocol version, and expiry time.
- PIN expiry and rotation automatically invalidate old QR codes.
- Scanning still requires a visible Yes/No approval on the Windows host.
- The Android app can scan the QR or open `lctremote://pair` links.
- A confirmation sheet is shown before the Android app requests the session.

## Direct touch changes

- A tap now moves to the final release coordinate before clicking.
- Network move events are flushed before click injection.
- Mobile tap/drag thresholds were separated to reduce accidental drags.
- Long press moves to the intended point before issuing a right click.
- Control-mode touch no longer moves the Windows cursor immediately on finger-down.

## Direction of control

v0.8 supports:

- Windows controlling Windows.
- Android controlling Windows.
- Mobile/browser participants collaborating with separate cursors.

v0.8 does not expose Android as a host for PC-to-phone screen control. That is a separate Android Host product requiring MediaProjection consent, a foreground capture service, and an explicitly enabled accessibility interaction service.
