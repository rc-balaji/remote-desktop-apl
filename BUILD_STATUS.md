# Build Status — Texiol's Dexk v1.1.0

## Passed in this package

- Go formatting, unit tests, race-safe state design review, and `go vet`.
- Windows x64 cross-compilation to a real PE32+ GUI executable.
- JavaScript syntax validation for the host and remote controllers.
- Host/remote HTML ID validation with no duplicate or missing referenced IDs.
- GitHub Actions YAML parsing and Android manifest XML parsing.
- API smoke test for host status, preference persistence, receiving, session creation, and Guide Pointer isolation.
- Unit tests for routed-IP preference, host preference normalisation, control lease release, and hidden control-owner overlay.

## Release file

- `dist/Texiol-Dexk-v1.1.0.exe`
- SHA-256: `685d8e480af8d5b02c9629b8d5ab73b4c8e42f16bbe0da7ebf453993d1ec09cf`
- Authenticode: not signed in this environment

## Environment boundary

The Android controller source is included, but an APK/AAB was not compiled locally because the Android SDK is unavailable here. The included GitHub workflow builds and signature-verifies the Android release. Physical Windows and Android soak testing remains required before commercial deployment.
