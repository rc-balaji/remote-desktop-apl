# Build status — v0.8.0

## Windows

- Go tests: passed
- Go vet: passed
- JavaScript syntax validation: passed
- QR symbol generated and decoded with OpenCV during build validation: passed
- Host API smoke test: passed
- Pairing URI generation: passed
- QR SVG endpoint: passed
- Windows x86-64 cross-compilation: passed
- Output: `dist/LCTRemoteAssist-Pairing-v0.8.0.exe`
- Signing: unsigned evaluation build

## Android

- Source updated to version 0.8.0.
- QR scanner integration: included using ZXing Android Embedded 4.3.0.
- Deep-link pairing handler: included.
- System-bar and fullscreen transitions: updated.
- An Android SDK was not available in the local build container, so an APK was not compiled locally.
- GitHub Actions workflow is included to build `app-debug.apk`.

## Physical tests still required

- Multiple Android navigation modes: gesture navigation and three-button navigation.
- Camera permission denial/retry.
- QR scan from different screen brightness levels.
- Direct touch on high-DPI and multi-monitor Windows hosts.
- One-hour Windows/Android session soak test.
