# Android and workflow fixes — v0.9.0

- Replaced invalid `IntentIntegrator.QR_CODE_TYPES` with `BarcodeFormat.QR_CODE.name()`.
- Removed API-30-only inset classes from the Android launcher path.
- Added startup exception capture and a diagnostic fallback view.
- Added full-page scrolling and Android navigation-bar bottom clearance.
- Added Android QR generation and Android Host beta.
- Changed signed workflow conditions from direct `secrets.*` checks to job-level `env.*` checks.
