# Upload this folder as one Git repository

Expected root structure:

```text
.github/workflows/
android-controller/
cmd/
docs/
winres/
build-windows.ps1
go.mod
README.md
```

## Development build

`Build Windows and Android` creates:

- Windows EXE.
- Controller APK/AAB.
- Host Beta APK/AAB.
- SHA-256 files.

Because this job contains several files, GitHub downloads the Actions artifact as a ZIP archive.

## Direct APK download

GitHub's Actions artifact UI archives artifacts. Use `Publish Direct Release Files` to attach the raw files to a GitHub Release. Release assets download directly with their native extension.

## Recommended testing order

1. Install Controller APK and test Android → Windows.
2. Upload Controller AAB to Play Internal testing.
3. Test Host Beta only on a dedicated test phone.
4. Complete AccessibilityService and MediaProjection Play Console declarations before submitting Host Beta.
