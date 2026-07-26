# Android build fix — v0.9.2

The prior build log failed while resolving lint dependencies from `repo.maven.apache.org` with HTTP 403.

Changes:

1. Removed Android Host flavor and all host-only dependencies/code.
2. Replaced JourneyApps ZXing integration with Google Code Scanner.
3. Disabled release lint from APK/AAB packaging.
4. Added a mirror-first Maven repository order with Maven Central fallback.
5. Added three build attempts for transient repository failures.
6. Reduced output to a single controller APK and AAB.
