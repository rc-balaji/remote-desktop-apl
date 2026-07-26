# Build Status — v0.9.1 Play-Safe Packaging RC

## Implemented

- Android product split into Controller and Host Beta flavors.
- Controller flavor excludes AccessibilityService, MediaProjection, and foreground host service from its compiled source set and manifest.
- Host Beta includes explicit user consent, foreground screen-sharing flow, and prominent AccessibilityService disclosure.
- Release-mode APK and AAB workflows.
- Persistent Android signing-key support through GitHub Secrets.
- Ephemeral evaluation signing for ordinary CI when secrets are absent.
- Direct raw APK/AAB/EXE publishing through GitHub Releases.
- Windows output renamed to `dist/LCTRemoteAssist-Universal-v0.9.1.exe`.

## Validation performed in this environment

- GitHub workflow YAML parsing: passed.
- Go tests: passed.
- Windows x86-64 cross-build: passed; PE32+ GUI executable generated.
- Android source-set and manifest structure inspection: passed.
- Android Java structural syntax check: passed.
- Workflow YAML parsing: passed.
- Sensitive permission separation check: passed.

## Environment limitation

The local container does not currently include the Android SDK/Gradle toolchain. The Android variants must be compiled by the included GitHub Actions workflow. The workflow verifies both APK signatures with `apksigner`.

## Distribution truth

A signed release and Controller/Host separation reduce Play Protect risk, but cannot guarantee that a newly sideloaded low-reputation application will never receive a warning. Google Play Internal/Closed testing is the recommended install path.
