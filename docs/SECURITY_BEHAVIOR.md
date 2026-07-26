# Dexk v1.3.1 security behavior statement

- Local LAN/VPN only; no internet relay.
- Receiver starts only after the host clicks Start receiving.
- 8-digit PIN expires after five minutes and rotates after successful pairing.
- Windows displays a native Allow/Decline prompt.
- Control, clipboard, and file transfer default to off.
- Maximum four active sessions; idle sessions expire.
- No unattended access, persistence, auto-start, service, driver, or scheduled task.
- Local dashboard binds to loopback; receiver binds to the LAN port only while receiving.
- Incoming files are size-limited and saved to a dedicated directory.
- Build is not packed or obfuscated.
