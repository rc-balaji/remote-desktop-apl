# Device ID and Relay Architecture — Dexk v1.2

## Why the Device ID does not decrypt to an IP address

A public identifier should not expose a private/public network address. Addresses change when a laptop moves between Wi-Fi, Ethernet, VPN, office and home networks. Dexk therefore uses a stable device identity and a live relay directory.

## Identity

- On first run, Windows generates an Ed25519 key pair.
- The private key is saved in `%LOCALAPPDATA%\Texiol\Dexk\device_identity.json` with user-only file permissions where supported.
- The displayed 12-digit Device ID is derived from the public key and includes a Luhn check digit to catch typing mistakes.
- The relay verifies signed registration and heartbeat messages. A different public key cannot register over an existing live Device ID.

## Connection flow

1. Receiver starts Dexk and enables Relay in Settings.
2. Receiver signs in to the relay with its Device ID and public key.
3. Controller enters the numeric Device ID.
4. Relay checks online presence and queues a consent request.
5. Receiver validates the expiring one-time PIN and shows a native Allow/Decline dialog.
6. After approval, the relay creates separate random session tokens for the receiver and controller.
7. Frames and control messages are transported through bounded queues. Only the latest screen frame is retained.

## Direct mode

LAN/VPN direct address connections still work without a relay. QR pairing automatically selects relay mode only while the receiver is actually registered; otherwise it uses the routed LAN address.

## Production deployment

Run `cmd/dexk-relay` behind HTTPS. Configure the repository variable `DEXK_RELAY_PUBLIC_URL` before building Windows and Android clients. See `deploy/README.md`.
