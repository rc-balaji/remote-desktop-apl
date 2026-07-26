# Windows Defender, SmartScreen, and release signing

Dexk performs screen capture and approved remote input, so it must be distributed transparently and signed consistently.

## What v1.3.0 changes

- Removes the cloud relay and all relay binaries.
- Uses a normal unpacked PE executable.
- No UPX, obfuscation, self-extraction, hidden service, scheduled task, startup entry, or unattended mode.
- Includes consistent company, icon, filename, and version metadata in Windows builds.
- Keeps mouse/keyboard, clipboard, and file permissions visible and host-controlled.
- Produces SHA-256 checksums and a Defender submission bundle.

## What code cannot guarantee

An unsigned new executable can still be warned about or quarantined. There is no legitimate code change that guarantees bypassing Defender. Production distribution requires:

1. A verified Texiol Authenticode/code-signing identity.
2. SHA-256 signing with RFC 3161 timestamping.
3. Signature verification before publishing.
4. Consistent signing identity for future releases.
5. Submission to Microsoft Security Intelligence if a clean signed build is incorrectly detected.

The GitHub workflow supports a PFX supplied through repository secrets:

```text
WINDOWS_CERTIFICATE_BASE64
WINDOWS_CERTIFICATE_PASSWORD
```

Never disable Microsoft Defender or add a broad security exclusion to distribute Dexk.
