# Build Status — Texiol's Dexk v1.0.0

## Validated in this package

- Product rebranded to **Dexk by Texiol** across Windows, Android, QR links, source, release names, and metadata.
- Original logo delivered as SVG, PNG exports, Windows ICO, and Android vector resources.
- Windows Guide Pointer and Control cursor paths separated.
- Guide Pointer input does not call Windows input injection.
- A single control lease prevents multiple participants from fighting over Windows' one system cursor.
- Control-owner release is handled on mode switch, disconnect, timeout, receiving stop, and permission revocation.
- Horizontal wheel events added for touchpad scrolling.
- Desktop and mobile web JavaScript syntax validation passed.
- Go formatting, tests, vet, and Windows cross-compilation passed.
- Workflow YAML and Android XML validation passed.
- Android package contains controller functionality only; Android hosting and phone mirroring are absent.

## Environment boundary

The Windows executable was cross-compiled in this environment. It was not Authenticode-signed because no verified Texiol private signing certificate was provided.

The Android source is complete and included, but an APK cannot be compiled locally without an Android SDK. The GitHub Actions workflow builds and signature-verifies the APK/AAB. A physical Android and two-PC soak test remain necessary before production deployment.
