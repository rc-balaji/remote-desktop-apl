# Android trust, Play Protect, and Google Play release guide

## Why the previous APK was more likely to be blocked

The earlier build produced a debug APK and bundled both controller and Android-host capabilities in one package. The Android-host side declared MediaProjection and an AccessibilityService. Those capabilities are legitimate for visible remote support, but they are sensitive and receive additional review from Android and Google Play.

v0.9.1 separates the Android product into two release variants:

1. **LCT Remote Controller** (`com.laconfianza.lctremote.controller`)
   - Controls a Windows or approved Android receiver.
   - QR scan and QR share.
   - No AccessibilityService.
   - No MediaProjection.
   - No foreground host service.
   - Recommended for normal installation and Google Play internal testing first.

2. **LCT Remote Host Beta** (`com.laconfianza.lctremote.host`)
   - Shares the Android screen after the Android system MediaProjection prompt.
   - Optional remote taps/swipes/text after the user separately enables the AccessibilityService.
   - Shows a prominent in-app disclosure before opening Accessibility settings.
   - Requires the relevant Play Console declarations, listing disclosure, privacy policy, and review evidence.

## Release signing

Do not distribute the debug APK. Configure one persistent Android signing key in GitHub Secrets:

- `ANDROID_KEYSTORE_BASE64`
- `ANDROID_KEYSTORE_PASSWORD`
- `ANDROID_KEY_ALIAS`
- `ANDROID_KEY_PASSWORD`

Generate a key once and protect it. Every future update must use the same signing identity.

Example local key creation:

```bash
keytool -genkeypair -v \
  -keystore lctremote-release.jks \
  -alias lctremote \
  -keyalg RSA -keysize 4096 -validity 10000 \
  -dname "CN=La Confianza Technologies, OU=Engineering, O=La Confianza Technologies, C=IN"
```

Convert the JKS file to a single-line Base64 value before adding it as a GitHub secret.

Linux:

```bash
base64 -w 0 lctremote-release.jks
```

PowerShell:

```powershell
[Convert]::ToBase64String([IO.File]::ReadAllBytes("lctremote-release.jks"))
```

## Which output to use

- Direct phone testing: signed Controller `.apk`.
- Google Play upload: Controller `.aab`.
- Android Host evaluation: signed Host Beta `.apk` on explicitly approved test devices.
- Google Play Host submission: Host Beta `.aab` only after completing sensitive API declarations and review preparation.

## Direct downloads from GitHub

GitHub Actions workflow artifacts are archived by GitHub. To get a direct raw APK download:

1. Configure the Android signing secrets.
2. Push a tag, for example `v0.9.1`, or manually run **Publish Direct Release Files**.
3. Open the repository **Releases** page.
4. Download the raw `.apk`, `.aab`, or `.exe` asset.

## Google Play Console checklist

### Controller

- Upload `LCTRemote-Controller-v0.9.1.aab` to Internal testing.
- Complete Data safety accurately.
- Provide a privacy policy.
- Explain camera use: QR scanning only after a user action.
- Do not describe Android-host control in the Controller listing because it is not part of that package.

### Host Beta

- Document Accessibility API use in the listing and Play Console declaration.
- Show the in-app prominent disclosure in the review video.
- Demonstrate user-initiated screen sharing and the permanent foreground notification.
- Demonstrate that every remote connection requires final visible approval.
- Explain that the service does not approve permissions, bypass Android security, or act autonomously.
- Complete the foreground service / MediaProjection declarations.
- Provide accountless review steps and a LAN test setup.

## Limit that code cannot remove

A properly signed release and a lower-permission Controller package substantially improve trust and distribution, but no source-code change can guarantee that Play Protect will never warn about a newly sideloaded or low-reputation app. The most reliable distribution path is Google Play Internal/Closed testing followed by an approved Play release.
