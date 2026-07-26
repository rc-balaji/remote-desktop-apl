# Single Git repository workflow

Keep the whole extracted project at the repository root.

## Normal CI build

1. Open **Actions**.
2. Select **Build Windows and Android**.
3. Select **Run workflow**.

The workflow builds one Windows EXE and one Android controller APK/AAB pair.

## Direct raw downloads

GitHub Actions artifacts are archive downloads. For raw `.exe`, `.apk`, and `.aab` release assets:

```bash
git tag v0.9.2
git push origin v0.9.2
```

The **Publish Direct Release Files** workflow creates or updates the GitHub Release.

## Android signing secrets

- `ANDROID_KEYSTORE_BASE64`
- `ANDROID_KEYSTORE_PASSWORD`
- `ANDROID_KEY_ALIAS`
- `ANDROID_KEY_PASSWORD`

Without them, the regular CI workflow creates an evaluation key. Use a permanent key for Play Store updates.
