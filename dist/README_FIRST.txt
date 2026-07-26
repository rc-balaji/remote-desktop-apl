LCT Remote Assist v0.9.0 Universal Pairing RC

Windows executable:
  LCTRemoteAssist-Universal-v0.9.0.exe

Android APK:
  Build through GitHub Actions -> Build Windows and Android.
  Artifact: LCTRemoteMobile-v0.9.0-debug-apk/app-debug.apk

Pairing:
  - Windows Receive generates QR; Android/Windows Connect scans it.
  - Android Host beta generates QR; Windows/Android Connect scans it.

Security:
  - Trusted LAN/VPN only.
  - Visible approval is required.
  - Android screen share requires MediaProjection consent.
  - Android input requires the user-enabled accessibility interaction service.
