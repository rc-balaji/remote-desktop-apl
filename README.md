# LCT Remote Assist v0.9.1 — Play-Safe Packaging RC

Single repository containing:

- Windows receiver/controller engine.
- Android **Controller** release variant.
- Android **Host Beta** release variant.
- QR pairing in both receive/control journeys.
- GitHub Actions builds and direct GitHub Release publishing.

## Why there are two Android APKs

The earlier universal APK combined ordinary controller features with sensitive Android-host capabilities. v0.9.1 separates them:

| Android package | Purpose | Sensitive host APIs |
|---|---|---|
| `LCTRemote-Controller-v0.9.1.apk` | Android → Windows/approved host | No AccessibilityService, no MediaProjection |
| `LCTRemote-Host-Beta-v0.9.1.apk` | Windows/Android → Android | MediaProjection and optional AccessibilityService |

Use **Controller** for normal phone testing and Play Internal testing first. Use **Host Beta** only on approved test devices and complete the Play Console sensitive-API declarations before store submission.

## Build in GitHub Actions

Run:

```text
Actions → Build Windows and Android → Run workflow
```

Outputs:

```text
LCTRemoteAssist-v0.9.1-Windows
LCTRemote-Android-v0.9.1
```

GitHub Actions artifacts are archives. For raw direct-download `.apk`, `.aab`, and `.exe` files, configure release-signing secrets and run:

```text
Actions → Publish Direct Release Files
```

or push a tag:

```bash
git tag v0.9.1
git push origin v0.9.1
```

Then download the raw files from the repository **Releases** page.

## Required Android release secrets

- `ANDROID_KEYSTORE_BASE64`
- `ANDROID_KEYSTORE_PASSWORD`
- `ANDROID_KEY_ALIAS`
- `ANDROID_KEY_PASSWORD`

Without those secrets, the normal build workflow creates a release-mode APK using an ephemeral evaluation key. It can be used for one build test, but future APKs will not update it because the signing identity changes. Production and Play releases require a persistent key.

## Security and consent

- No hidden mode or unattended access.
- Screen sharing starts only after the Android system MediaProjection prompt.
- Host Beta shows a prominent AccessibilityService disclosure before opening Settings.
- Every incoming session requires visible host approval.
- Controller variant does not compile or declare Android-host services.
- Current direct networking is intended for trusted LAN/VPN use.

Read:

- `docs/PLAY_PROTECT_AND_GOOGLE_PLAY.md`
- `docs/SECURITY.md`
- `docs/TEST_PLAN.md`
- `docs/PRIVACY_POLICY_TEMPLATE.md`
