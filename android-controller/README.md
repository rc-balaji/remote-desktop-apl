# LCT Remote Android v0.9.1

Two release variants are built from this module.

## Controller

Package: `com.laconfianza.lctremote.controller`

- QR scan and QR invitation generation.
- Android controls an approved Windows/Android receiver.
- No AccessibilityService.
- No MediaProjection.
- Recommended first candidate for Google Play Internal testing.

## Host Beta

Package: `com.laconfianza.lctremote.host`

- Android screen sharing after MediaProjection consent.
- Optional approved remote gestures through AccessibilityService.
- Prominent disclosure shown before Accessibility settings.
- Requires Google Play sensitive API declarations and review preparation.

## Build

```bash
gradle assembleControllerRelease bundleControllerRelease \
       assembleHostRelease bundleHostRelease
```

Release signing is configured through environment variables:

```text
ANDROID_KEYSTORE_PATH
ANDROID_KEYSTORE_PASSWORD
ANDROID_KEY_ALIAS
ANDROID_KEY_PASSWORD
```
