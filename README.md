# Texiol's Dexk v1.3.0

Consent-based Windows remote support for trusted local networks.

## Supported connections

- Windows PC → Windows PC over LAN or trusted VPN
- Android phone → Windows PC over LAN or trusted VPN
- Local Device ID or direct IPv4 address

No cloud relay, public internet routing, phone hosting, unattended access, service installation, or auto-start is included.

## Local Device ID

Dexk converts the selected private IPv4 address into a reversible 12-digit local code. Example:

```text
10.67.44.83  <->  306 177 551 422
```

Equivalent inputs are accepted:

```text
306177551422
306 177 551 422
306-177-551-422
DEXK-306-177-551-422
```

This ID is an address encoding, not encryption. The one-time PIN and visible host approval remain mandatory.

## Repository layout

```text
cmd/dexk/                 Windows engine and embedded desktop/controller UI
internal/lanid/           Reversible local IPv4 ID codec and tests
android-controller/       Android controller-only application
.github/workflows/        Windows/Android build, signing, and direct releases
scripts/                  Signing-key and Defender-submission helpers
winres/                   Windows icon and version resources
docs/                     Architecture, security, testing, and release notes
```

## Build Windows locally

From Windows PowerShell with Go installed:

```powershell
./scripts/build-local-windows.ps1
```

Output:

```text
dist/Texiol-Dexk-v1.3.0.exe
```

## GitHub build

Run **Build Dexk Windows and Android**. It produces:

```text
Texiol-Dexk-v1.3.0.exe
Texiol-Dexk-Mobile-v1.3.0.apk
Texiol-Dexk-Mobile-v1.3.0.aab
```

For a trusted Windows release, configure the Texiol Authenticode certificate secrets before building. See `docs/WINDOWS_DEFENDER_AND_SIGNING.md`.
