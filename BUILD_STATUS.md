# Build status — v0.8.1

## Completed

- Combined Windows + Android single repository: passed
- Go unit tests: passed
- Go vet: passed
- Windows x64 cross-build: passed
- Windows executable format: PE32+ GUI x86-64
- Android QR compile blocker: corrected
- Root GitHub Actions workflow paths: validated
- QR scan constant: `BarcodeFormat.QR_CODE.name()`
- Output: `dist/LCTRemoteAssist-Pairing-v0.8.1.exe`
- Android source artifact: `dist/LCTRemoteMobile-v0.8.1-Android-Project.zip`

## Windows artifact

- SHA-256: `9d1c2ced4b55c2a1e613ed14561a48f87d65364b2517ec458fc3ead2bfeed266`
- Size: 8861696 bytes
- Signature: unsigned evaluation build

## Android build

The Android source is included under `android-controller`. GitHub Actions compiles it using Android SDK 36, Java 17, Gradle 8.13, and ZXing Android Embedded 4.3.0. The previous `QR_CODE_TYPES` compile error is removed.
