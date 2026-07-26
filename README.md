# LCT Remote Assist v0.9.2 — Controller-Only Mobile Release

One Git repository contains:

- Windows receiver/controller application for PC → PC remote support.
- Android controller application for phone → Windows control.
- Windows-generated expiring QR pairing.
- Android QR scanner and manual connection.

## Removed from Android

The Android app cannot receive connections and cannot share or mirror the phone screen. The following are absent from the manifest and source:

- AccessibilityService
- MediaProjection
- foreground screen-sharing service
- Android-host mode
- mobile QR generator
- unattended access

## Supported directions

| Direction | Status |
|---|---|
| Windows → Windows | Supported |
| Android → Windows | Supported |
| Windows → Android | Removed |
| Android → Android | Removed |

## Build from GitHub

Run **Actions → Build Windows and Android**.

Outputs:

- `LCTRemoteAssist-ControllerOnly-v0.9.2.exe`
- `LCTRemote-Mobile-Controller-v0.9.2.apk`
- `LCTRemote-Mobile-Controller-v0.9.2.aab`

Actions artifacts are archive downloads. To publish raw files for direct download, configure signing secrets and run **Publish Direct Release Files**, or push tag `v0.9.2`.

## Android build reliability

The Android project:

- uses Google Code Scanner instead of the embedded ZXing activity;
- does not request camera permission;
- disables release lint from the packaging path;
- uses a Maven Central mirror before the default endpoint;
- retries transient dependency downloads three times.

## Network boundary

Use on a trusted LAN or trusted VPN. Do not expose the local HTTP port directly to the public internet.
