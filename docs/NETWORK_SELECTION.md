# Network Address Selection

Dexk v1.1 no longer selects the first private IPv4 address.

## Automatic mode

The engine opens a short UDP route probe. No application payload is transmitted; the socket is used to learn which local IPv4 address the operating system selected for the active route. That address is marked as recommended and advertised in the QR and direct connection address.

For a computer with:

- `192.168.56.1` on a host-only/virtual adapter; and
- `10.67.44.83` on Wi-Fi with the active default route,

Dexk should advertise `10.67.44.83`.

## Manual override

Settings → Network Routing lists every active IPv4 address. The operator can choose another address for a trusted VPN or a specialised network. If the selected adapter disappears, Dexk safely falls back to automatic routing.
