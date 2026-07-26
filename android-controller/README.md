# LCT Remote Mobile v0.9.0

Android companion with two journeys:

## Control a device

- Scan a Windows or Android receiver QR.
- Manual address and PIN entry.
- Windows direct-touch and trackpad controller through the receiver web client.
- Scrollable launcher with Android navigation-bar clearance.

## Share this phone — Android Host beta

- Explicit MediaProjection screen-sharing consent.
- Foreground host service on LAN/VPN port 45921.
- Expiring eight-digit PIN and QR generator.
- Visible approval dialog for each incoming session.
- View-only mode by default.
- Optional accessibility interaction service for taps, swipes, Back, Home, and text.

## Build

From the repository root run the GitHub workflow:

```text
Actions → Build Windows and Android → Run workflow
```

Artifact:

```text
LCTRemoteMobile-v0.9.0-debug-apk/app-debug.apk
```

This is a LAN/VPN release candidate. Do not expose its ports directly to the public internet.
