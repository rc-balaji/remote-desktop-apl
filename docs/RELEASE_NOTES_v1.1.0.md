# Texiol's Dexk v1.1.0 — Input & Network Release Candidate

## Cursor architecture

- Guide Pointer sessions remain independent coloured overlays.
- Guide Pointer movement and clicks never call Windows input injection; clicks create a visual pulse only.
- One approved Control owner at a time can operate Windows' native cursor.
- The Control owner's coloured arrow is hidden by default, eliminating the appearance that it is glued to or pulling the native cursor.
- An optional host preference can show a small control-owner halo instead of a second arrow.

## Performance

- Capture resolution, frame-rate target, and JPEG quality are host-configurable.
- The capturer reuses its JPEG buffer and keeps only the newest published frame.
- Static desktops skip redundant frame publication.
- Cursor overlay repainting is state-driven rather than a continuous full-rate repaint.
- Mobile relative movement now accumulates unsent deltas instead of replacing them.
- Scroll input is coalesced into bounded vertical and horizontal queues.

## Mobile controller preferences

- Pointer-speed slider from 0.5× to 4×.
- Off, adaptive, and fast pointer acceleration.
- Independent vertical and horizontal scroll speed.
- Natural or standard direction for each scroll axis.
- Tap-to-click, long-press right-click, and touchscreen-drag toggles.
- Floating touchpad size and opacity.
- Accent colour and compact/comfortable control density.
- Preferences persist in Android SharedPreferences and browser local storage.

## Network selection

- Automatic address selection now follows the IPv4 route selected by the operating system.
- All active IPv4 adapters are displayed in Settings.
- The user can override the advertised address when using a VPN, virtual adapter, or unusual LAN.
- The currently selected adapter is displayed beside the receiver address.

## UI and fitting

- Diagnostics cards follow the active theme instead of rendering as bright white blocks.
- Midnight, Graphite, and Light host themes are available.
- Violet, blue, teal, rose, and amber accents are available.
- Remote canvas, QR, logos, and preview images use contain/fitted rendering.
- A ResizeObserver recalculates the remote fit when the viewport changes.
- Floating-touchpad positioning is relative to the remote viewer, animation-frame driven, clamped, and persisted.

## Security boundary

This release remains a trusted-LAN/trusted-VPN release candidate. It does not include a public relay, NAT traversal service, or transport TLS termination. Do not expose the receiver port directly to the public Internet.
