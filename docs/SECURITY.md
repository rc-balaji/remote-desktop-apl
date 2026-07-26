# Security boundary

v0.5 is a consent-based LAN/VPN engineering build, not an internet-facing remote-access service.

## Present safeguards

- Receiving disabled by default
- Six-digit one-time PIN regenerated on every start
- Native Windows approval dialog for every session
- Eight PIN attempts per source IP per minute
- 256-bit random session token
- Five-minute inactive-session expiry
- Loopback-only host administration API
- Immediate permission revocation
- File-size and filename sanitization
- Local event logging
- No unattended mode, persistence, startup registration or hidden operation

## Critical limitation

Remote traffic is HTTP. The PIN, screen frames and input traffic are not transport encrypted. Use only on a trusted private LAN or inside a trusted VPN. Do not expose TCP port 45911 to the internet.

A public SaaS release requires authenticated encryption, device identity, certificate rotation, relay isolation, TURN/QUIC infrastructure, abuse controls, signed updates and external security review.
