# LCT Remote Assist v0.9.0 — Universal Pairing RC

A single-repository remote-support release candidate containing:

- Windows receiver and PC-to-PC controller shell.
- Android controller for Windows.
- Android Host beta for PC-to-phone viewing and consent-based interaction.
- QR generation and QR scanning on both Windows and Android.

## Pairing model

### Windows receives

1. Open the Windows app.
2. Choose **Receive** and start receiving.
3. Windows shows an expiring QR and PIN.
4. Android scans the QR, or another Windows PC uses **Connect → Scan pairing QR**.
5. Windows displays final approval.

### Android receives — Host beta

1. Open the Android app and choose **Start Android Host**.
2. Approve Android's screen-sharing prompt.
3. Optionally enable the **LCT Remote interaction service** for taps, swipes, Back, Home, and text input.
4. Android shows an expiring QR and PIN.
5. A Windows PC or another Android device scans the QR.
6. Keep LCT Remote visible on the phone for the final approval prompt.

## Important Android Host limitations

Android Host is a beta LAN/VPN implementation:

- It requires explicit MediaProjection screen-sharing consent for each host run.
- Touch control requires the user to enable the accessibility interaction service.
- If the interaction service is disabled, the session remains view-only.
- Keep the Android app open while approving a new connection.
- Do not expose ports 45911 or 45921 directly to the public internet.

## Repository layout

```text
cmd/lctremote/                  Windows engine and browser shell
android-controller/             Android controller + Android Host beta
.github/workflows/build-all.yml Builds EXE and APK
.github/workflows/build-signed-release.yml
                                Optional Authenticode Windows release
winres/                         Windows resource metadata
```

## Build both products in GitHub Actions

Open:

```text
Actions → Build Windows and Android → Run workflow
```

Artifacts:

```text
LCTRemoteAssist-v0.9.0-Windows
LCTRemoteMobile-v0.9.0-debug-apk
```

## Signed Windows workflow

The signed workflow no longer references `secrets.*` directly in a step condition. Certificate secrets are mapped to job environment variables and the conditions check `env.WINDOWS_CERTIFICATE_BASE64`.

Optional repository secrets:

```text
WINDOWS_CERTIFICATE_BASE64
WINDOWS_CERTIFICATE_PASSWORD
```

Without these secrets, the workflow produces an explicitly marked unsigned evaluation build.

## Android launch hardening

v0.9 removes API-30-only window classes from the launcher path, uses a scrollable native home screen, and records uncaught failures privately at:

```text
Android app private files/last_crash.txt
```

A startup exception is caught and rendered as a diagnostic screen instead of silently closing the activity.
