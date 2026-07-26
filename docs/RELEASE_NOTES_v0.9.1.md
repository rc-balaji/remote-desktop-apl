# v0.9.1 Release Notes

## Android packaging redesign

- Added Play-friendly Controller flavor.
- Moved MediaProjection and AccessibilityService to Host Beta only.
- Added stable release-signing support.
- Added release APK and App Bundle outputs.
- Added direct GitHub Release publishing.
- Added prominent AccessibilityService disclosure.
- Added Controller-side QR generator and receiver QR scanner.

## Workflow behavior

- Actions artifacts remain ZIP archives because GitHub archives workflow artifacts.
- Tagged releases publish raw `.apk`, `.aab`, and `.exe` files for direct download.
