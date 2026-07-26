# v0.9.0 Release Notes

## Fixed

- GitHub Actions signed workflow no longer fails with `Unrecognized named-value: secrets`.
- QR scanner uses the supported ZXing QR format string.
- Android launcher no longer references API-30-only inset controller classes.
- Android home page is fully scrollable with navigation-bar bottom clearance.
- Startup failures write a private crash report and display a fallback screen.

## Added

- Windows camera QR scanner with pairing-link paste fallback.
- Windows QR generator for receiving sessions.
- Android QR scanner for outgoing sessions.
- Android QR generator while Android Host is receiving.
- Android Host beta using MediaProjection and a foreground service.
- Consent prompt on the Android host for each incoming session.
- Optional Android accessibility interaction service for taps, swipes, Back, Home, and text.
- View-only behavior when the interaction service is disabled.
- Expiring eight-digit mobile-host PIN that rotates after approval.
