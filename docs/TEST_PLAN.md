# Windows and Android test plan — v0.8

## Windows receive and QR

1. Close older LCT Remote processes.
2. Run v0.8 and start receiving.
3. Confirm address, PIN, device ID and QR appear.
4. Scan the QR and verify the detected address/PIN match the host.
5. Wait five minutes and confirm an expired QR is rejected.
6. Approve a session and confirm the PIN/QR rotate.

## Mobile viewport

Test on gesture navigation and three-button navigation:

- The pre-session page scrolls from header through the Request connection button.
- Status and navigation bars do not cover fields or buttons.
- Keyboard opening does not permanently hide the CTA.
- Rotation preserves access to all fields.

## Direct touch

- Tap four desktop corners and the centre.
- Tap small Windows controls such as close/minimise buttons.
- Double-tap a desktop icon.
- Long-press for right-click.
- Drag a window without accidental clicks.
- Use pinch zoom, two-finger scroll and Fit screen.
- Confirm Pointer mode never moves the physical Windows cursor.

## Stability

- One-hour connected soak.
- Ten minutes of rapid touch/trackpad movement.
- Ten minutes static desktop.
- Repeated connect/disconnect and permission revocation.
- Confirm bounded memory and no Windows “Not Responding” state.
