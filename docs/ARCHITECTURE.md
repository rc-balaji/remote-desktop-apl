# Dexk v1.3.0 local architecture

## Processes and boundaries

- One Windows GUI executable embeds the local host dashboard and remote controller web UI.
- Host dashboard listens on loopback port `45910`.
- Remote receiver listens on local port `45911` only while receiving is enabled.
- Screen capture, JPEG encoding, networking, and input handling use background workers and bounded/latest-state queues.
- Android is controller-only and connects directly to the decoded Local Device ID or private IPv4 address.

## Local Device ID

The selected private IPv4 address is converted into a reversible 12-digit ID using a versioned 32-bit Feistel permutation plus a Luhn check digit. No server lookup is required.

## Security model

- Local LAN or trusted VPN only.
- Short-lived PIN and native Windows approval.
- Capability toggles controlled by host.
- One native Windows control owner; multiple independent guide-pointer overlays.
- No service, persistence, unattended access, relay, or public port-forwarding design.
