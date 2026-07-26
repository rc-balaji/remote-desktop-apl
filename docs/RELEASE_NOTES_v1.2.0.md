# Texiol's Dexk v1.2.0 — Device ID & Cursor Stability

- Added persistent Ed25519-backed 12-digit Device IDs with check digits.
- Added the self-hostable Dexk Relay and Device-ID controller page.
- Added online/offline presence and saved-computer quick reconnect on Windows and Android.
- Fixed recursive cursor blinking by excluding the collaboration overlay from capture and removing `CAPTUREBLT`.
- Fixed web icon routing, browser favicons, PWA icons and Android adaptive launcher assets.
- QR pairing now selects relay only when the host is online; otherwise it uses the routed LAN address.
- Added rate limiting, replay protection, signed relay registration, bounded control queues and latest-frame-only relay delivery.
- Added Linux AMD64, Linux ARM64 and Windows relay build outputs.

- Fixed embedded CSS/JavaScript routing so the premium UI, logo, favicon and controller assets load from the packaged executable instead of showing browser placeholders.
