# Saved local computers and reachability

Dexk saves the most recent 12 local targets in the desktop browser profile and Android preferences.

For a 12-digit Local Device ID, the client decodes the ID to its private IPv4 address and checks whether TCP port `45911` is reachable.

Status meanings:

- **Online / reachable:** the host port is reachable; receiving may still require a fresh PIN and approval.
- **Offline / unreachable:** no route, firewall block, host stopped, IP changed, or device is on another network.
- **Direct LAN:** a manually entered address that is saved without a reversible Local Device ID.

Presence is a convenience indicator, not authentication. Every session still requires the one-time PIN and Windows Allow prompt.
