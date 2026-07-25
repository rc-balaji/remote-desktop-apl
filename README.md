# LCT Remote Assist Resilient v0.4.0

A consent-first Windows remote-support client plus an Android controller. This release concentrates on responsiveness under load and on practical phone-based control.

## Release files

- `dist/LCTRemoteAssist-Resilient-v0.4.0.exe` — compiled 64-bit Windows executable.
- `android-controller/` — Android Studio/Gradle project.
- `.github/workflows/build-all.yml` — builds both the Windows EXE and Android APK in GitHub Actions.

## What works

### Windows-to-Windows

- Visible incoming-session approval and one-time PIN.
- Encrypted live screen viewing.
- Separate collaboration pointer and explicit Control mode.
- Mouse and keyboard control.
- Clipboard text and file transfer.
- Copyable device address and PIN.

### Android-to-Windows

- Direct touch mode.
- Laptop-style trackpad mode.
- One-finger pointer movement and tapping.
- Long-press/right-click and two-finger scrolling.
- Left click, right click, Space, Enter, Backspace and Esc buttons.
- Android software keyboard input.
- Clipboard send/get.
- Phone-to-PC file upload through Android's document picker.
- Data-saver, balanced and high-detail screen modes.
- Pinch-to-zoom viewer.
- Host-side permission changes during the session.
- Latency display.

## Responsiveness architecture

v0.4 removes several sources of apparent Windows hangs:

1. The desktop viewer keeps only the newest compressed frame; stale frames are discarded.
2. JPEG decode and pixel conversion run outside the Windows UI thread.
3. Repaint notifications are coalesced instead of flooding the message queue.
4. The viewer reuses a persistent graphics backbuffer instead of creating a full-window bitmap on every frame.
5. Static desktops are detected before JPEG encoding and skipped between periodic refreshes.
6. Capture interval adapts to actual capture/encode/send time.
7. Permission, clipboard and disconnect operations no longer wait for network writes on the UI thread.
8. Remote collaboration-pointer updates are coalesced on the overlay window.
9. Android touch events use a bounded sender queue rather than spawning unlimited work.

## Connect from Android

1. Run `LCTRemoteAssist-Resilient-v0.4.0.exe` on the Windows PC.
2. Click **Start receiving**.
3. Open the Android controller.
4. Enter the Windows address shown by the EXE, for example `192.168.1.25:45900`.
5. Enter the six-digit one-time PIN.
6. The Android app automatically changes the desktop port `45900` to the mobile gateway port `45901`.
7. Approve the visible request on Windows.

Both devices must be on the same LAN/VPN or the relevant ports must be reachable. This release does not include a hosted AnyDesk-style numeric-ID relay service.

## Build Android APK with GitHub Actions

Upload this whole project to a GitHub repository, then open:

`Actions → Build Windows and Android → Run workflow`

Download the artifact named `LCTRemoteMobile-Android-v0.4.0`. Its ZIP contains `app-debug.apk`.

## Security model

- Every incoming session requires a one-time PIN and visible host approval.
- Desktop sessions use ephemeral X25519 and AES-256-GCM.
- Android sessions use ephemeral P-256 ECDH, transcript authentication tied to the PIN, and AES-256-GCM.
- Mouse/keyboard, clipboard and files can be revoked by the Windows host.
- No unattended access, hidden mode, service persistence, privilege escalation or lock-screen bypass is included.

This is an engineering preview, not a security-audited production remote-access platform. Read `docs/SECURITY.md` before exposing either port to the public internet.
