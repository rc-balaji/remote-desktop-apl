# Build Status — v0.9.2

## Completed

- Android Host source set removed.
- Phone screen mirroring removed.
- AccessibilityService and MediaProjection declarations removed.
- Mobile QR generator removed.
- Mobile QR scanner retained using Google Code Scanner.
- PC → PC and Android → PC flows retained.
- Android package simplified to one application ID: `com.laconfianza.lctremote.controller`.
- GitHub workflows simplified to one Android APK/AAB.
- Maven Central 403 mitigation added with mirror-first repositories, release-lint removal, and build retries.
- Windows source tests and cross-compilation performed for the packaged EXE.

## Validation boundary

The Android source and workflow are prepared for GitHub Actions. A physical Android launch test and signed Play Internal Testing build must still be completed in the user's repository.
