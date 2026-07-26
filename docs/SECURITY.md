# Security notes

Dexk v1.3.1 is designed for a trusted LAN or trusted VPN. Do not port-forward receiver port `45911` to the public internet.

Controls:

- receiving is manually started by the host;
- one-time PIN expires after five minutes and rotates after successful use;
- native Windows Allow/Decline prompt;
- control, clipboard, and files default to off;
- session and input rate limits;
- local-only Device ID encoding;
- no relay, auto-start, service, driver, unattended access, or hidden persistence.

The Local Device ID is reversible and must not be treated as a secret. It is only a convenient private-IP representation.
