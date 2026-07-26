# Uploading Dexk as one Git repository

1. Extract the complete project ZIP.
2. Upload the **contents** of the extracted directory to the repository root; do not upload the outer directory as an extra nesting level.
3. Commit and push to `main`.
4. Open **Actions → Build Windows and Android**.
5. Run the workflow.

The repository builds both products:

- `Texiol-Dexk-v1.1.0.exe`
- `Texiol-Dexk-Mobile-v1.1.0.apk`
- `Texiol-Dexk-Mobile-v1.1.0.aab`

For individual raw downloads rather than an Actions archive, configure signing and push:

```bash
git tag v1.1.0
git push origin v1.1.0
```

The **Publish Direct Release Files** workflow attaches each EXE/APK/AAB/checksum as a separate GitHub Release asset.
