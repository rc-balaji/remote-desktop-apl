# Texiol's Dexk v1.2.0

Consent-first remote desktop for Windows-to-Windows and Android-to-Windows control.

## New in v1.2

- Stable numeric Device ID
- Self-hostable Dexk Relay
- Online/offline saved-computer presence
- Cursor-recursion/blinking fix
- Correct desktop and Android icon assets
- QR automatically chooses relay or routed LAN mode

## Repository layout

```text
cmd/dexk/                 Windows receiver/controller engine and web shell
cmd/dexk-relay/           Device directory and relay transport
internal/deviceid/        Persistent Ed25519 identity and numeric ID
android-controller/       Android controller-only application
deploy/                   Docker Compose and HTTPS reverse-proxy example
.github/workflows/        Windows, Android, relay and release builds
```

## Build all products

Set the repository variable:

```text
DEXK_RELAY_PUBLIC_URL=https://relay.yourdomain.com
```

Then run **Actions → Build Dexk Windows Android Relay**.

Outputs:

```text
Texiol-Dexk-v1.2.0.exe
Texiol-Dexk-Mobile-v1.2.0.apk
Texiol-Dexk-Mobile-v1.2.0.aab
Dexk-Relay-linux-amd64
Dexk-Relay-linux-arm64
Dexk-Relay-windows-amd64.exe
```

## Device-ID connection

The ID is a stable public identifier derived from the device public key; it is not an encrypted IP address. The relay maps that identifier to the currently connected receiver. Every session still requires the expiring PIN and visible host approval.

## Multi-cursor behavior

Multiple Guide Pointers are independent overlays. Only one approved participant can control Windows' single native system cursor at a time.

## Security boundary

- No unattended access
- No hidden mode
- No Android phone hosting or phone-screen mirroring
- Host control, clipboard and files default OFF
- Production relay must use HTTPS
- Production EXE/APK releases must use permanent company signing keys

See `docs/DEVICE_ID_AND_RELAY.md`, `docs/CURSOR_BLINK_AND_MULTI_CURSOR.md`, and `deploy/README.md`.
