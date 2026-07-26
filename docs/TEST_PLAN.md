# Windows and mobile test plan

## Clean start

1. Close every v0.1–v0.4 process in Task Manager.
2. Run the v0.5 EXE.
3. Confirm an Edge/Chrome app-mode window opens.
4. Leave receiving paused for 15 minutes.
5. Confirm the UI remains clickable and Windows never appends “Not Responding” to the title.

## Host controls

- Start receiving and verify the PIN changes.
- Copy address, PIN and device ID.
- Navigate through all four top tabs.
- Toggle each permission from both the Home and Permissions pages.
- Stop receiving and confirm active sessions close.

## Remote browser

- Open the direct address from another device on the same LAN.
- Test incorrect PIN rejection and correct PIN approval.
- Decline one request and approve the next.
- Test direct touch, trackpad, clicks, wheel and keyboard.
- Send/get clipboard text.
- Upload a small file and verify it appears in Downloads.
- Revoke control while connected and confirm inputs stop.

## Stability soak

- Keep a session connected for at least 60 minutes.
- Move windows and play a video for 10 minutes.
- Leave the desktop static for 10 minutes.
- Confirm capture FPS falls naturally on a static screen and the UI stays responsive.
- Monitor Task Manager for unbounded memory growth.

## Expected limitations

- Single primary monitor capture
- JPEG rather than hardware H.264/AV1
- Trusted LAN/VPN only
- No UAC secure-desktop control
- No Ctrl+Alt+Delete
- No public relay or numeric-ID routing
