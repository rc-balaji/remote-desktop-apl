# GitHub single-repository instructions

Upload the contents of this directory to the repository root.

1. Deploy the relay using `deploy/`.
2. Create repository variable `DEXK_RELAY_PUBLIC_URL` with the HTTPS relay origin.
3. Configure Android signing secrets for repeatable updates.
4. Configure Windows Authenticode secrets for trusted releases.
5. Run **Build Dexk Windows Android Relay**.
6. Push tag `v1.2.0` to publish raw EXE/APK/AAB/relay files as GitHub Release assets.

GitHub Actions workflow artifacts are archives. GitHub Release assets are the direct individual downloads.
