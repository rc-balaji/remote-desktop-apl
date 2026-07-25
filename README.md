# LCT Remote Mobile v0.4.0

Android controller for `LCTRemoteAssist-Resilient-v0.4.0.exe`.

## Build APK

Upload this folder as a GitHub repository and run `Actions → Build Android Controller APK`, or open the project in Android Studio and build the debug APK.

The GitHub artifact contains:

`app/build/outputs/apk/debug/app-debug.apk`

## Connect

1. Start receiving in the Windows v0.4 EXE.
2. Enter the displayed Windows address, including `:45900` if shown.
3. Enter the one-time PIN.
4. The Android app automatically connects to the Windows mobile gateway on TCP 45901.
5. Approve the request on Windows.

See the main project README and security notes before exposing the gateway outside a LAN/VPN.
