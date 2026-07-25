# Security notes

## Consent boundaries

The host must start receiving, share a one-time PIN and approve the incoming request in a visible Windows dialog. Remote-control, clipboard and file permissions remain host-controlled throughout the session.

The project intentionally omits hidden operation, unattended persistence, lock-screen bypass, privilege escalation and security-software evasion.

## Cryptography

Windows-to-Windows sessions use ephemeral X25519 key agreement and AES-256-GCM encrypted frames.

Android-to-Windows sessions use ephemeral P-256 ECDH. The derived session key includes the ECDH secret, PIN, random salt and both nonces. HMAC authenticates the complete public-key/nonce transcript before AES-256-GCM traffic begins. A passive network capture therefore does not expose the six-digit PIN to a simple offline verifier based only on the transcript.

## Network exposure

Desktop direct sessions listen on TCP 45900. Android controller sessions listen on TCP 45901. Prefer LAN or an authenticated VPN. Do not broadly port-forward these ports on a production network without firewall restrictions, rate limiting, monitoring and an external security review.

## Review status

The source has not received an independent penetration test or formal cryptographic audit. Treat v0.4 as a controlled engineering preview.
