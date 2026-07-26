# Security notes — v0.8

- Receiving is off by default.
- Every session requires an unexpired eight-digit PIN.
- A successful connection rotates the PIN and QR.
- Every connection requires a visible native Windows approval.
- Mouse/keyboard, clipboard and file receiving default to disabled.
- Pointer mode does not inject operating-system clicks or keys.
- Host administration endpoints bind to loopback only.
- Connection attempts and input events are rate limited.
- Incoming files are bounded and saved atomically to a dedicated folder.
- No service, startup task, hidden mode or unattended password is installed.

The QR is equivalent to temporarily sharing the address and PIN. Display it only to the intended person. It does not bypass the Windows approval prompt.

This release is for a trusted LAN or trusted VPN. It does not provide TLS, public relay, NAT traversal, account authentication or secure-desktop/UAC control.
