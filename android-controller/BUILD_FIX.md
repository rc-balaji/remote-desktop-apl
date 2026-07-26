# Android build notes

- The app is a single controller-only application.
- Google Code Scanner replaces the embedded ZXing Activity integration.
- Mobile QR generation and Android-host dependencies are absent.
- Repositories are configured centrally with Google, a Maven Central mirror, Maven Central fallback, and Gradle Plugin Portal.
- The GitHub workflow retries transient dependency failures and signature-verifies the release APK.
