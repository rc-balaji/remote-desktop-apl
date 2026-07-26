# Dexk security notes

## Consent controls

- Receiving must be explicitly started.
- Pairing uses an expiring one-time PIN.
- Every new remote session requires visible Windows approval.
- Control, clipboard, and file permissions are host-controlled.
- Only one participant can hold the system-cursor control lease.

## Android permissions

The Android controller declares only network, Wi-Fi/network state, and vibration permissions. QR capture is delegated to Google Code Scanner. It contains no MediaProjection, AccessibilityService, Android receiver, phone-mirroring, or unattended-host capability.

## Deployment boundary

v1.0 is for trusted LAN or trusted VPN use. The receiver transport is not intended to be directly port-forwarded onto the public internet. Production public connectivity requires authenticated relay infrastructure, TLS, abuse controls, certificate rotation, and operational monitoring.

## Distribution signing

- Sign Windows builds with Texiol's verified Authenticode certificate and timestamp the signature.
- Sign Android builds with a permanent keystore or Play App Signing.
- Never distribute private keys inside the repository.
- Verify SHA-256 and platform signatures before publishing.
