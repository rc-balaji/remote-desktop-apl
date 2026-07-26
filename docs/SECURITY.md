# Security notes

- Every session requires receiving to be started manually.
- Every connection requires the current one-time PIN.
- Every connection requires a visible Windows approval prompt.
- Pointer mode does not inject operating-system input.
- Control, clipboard, files, and cursor overlays can be disabled independently by the host.
- Host administration endpoints bind to loopback only.
- Session tokens are random and expire when the session is removed.
- Incorrect PIN attempts are rate limited per source address.
- Incoming files are limited to 100 MB and saved to a dedicated Downloads directory.

## Not included

- TLS certificate management
- Public relay or rendezvous service
- NAT traversal
- Account authentication
- Unattended access
- Windows service or secure desktop
- UAC elevation handling
- Code signing
- Automatic security updates

Use v0.6 only on a trusted LAN or VPN during testing.
