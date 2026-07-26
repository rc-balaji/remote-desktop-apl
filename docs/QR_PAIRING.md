# Local QR pairing

The Windows host generates a QR containing:

- Local Device ID
- direct private IPv4 address and port
- current 8-digit one-time PIN
- PIN expiry time
- target type `windows`

The Android controller scans the QR and connects directly over the same LAN or trusted VPN. The phone does not generate a QR and cannot host its screen.

The QR does not bypass Windows approval. It expires with the PIN and is regenerated when receiving restarts or the selected network address changes.
