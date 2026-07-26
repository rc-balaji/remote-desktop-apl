# LCT Remote Assist — Collaborative v0.6.0

A consent-based Windows remote-support prototype for trusted LAN/VPN environments.

## What changed in v0.6

- First-class **PC-to-PC connection flow** inside the desktop app.
- Separate **Pointer** and **Control** interaction modes.
- Every approved participant gets a unique labelled colour cursor.
- Windows host overlay displays participant cursors without replacing the physical cursor.
- Host cursor is included in the captured frame so viewers can distinguish it from participant cursors.
- Responsive desktop experience organised around Home, Connect, Receive, Sessions, Files, and Settings.
- Mobile direct-touch mapping rebuilt for the actual rendered screen rectangle.
- Mobile gestures: tap, double-tap, drag, long-press right-click, two-finger scrolling, pinch zoom, fit-to-screen, and trackpad mode.
- Mobile control dock includes keyboard, clicks, Space, Enter, Backspace, Escape, clipboard, file upload, fullscreen, and zoom.
- Adaptive capture quality for Data Saver, Balanced, and High Detail sessions.

## Windows use

1. Run `LCTRemoteAssist-Collaborative-v0.6.0.exe` on both Windows computers.
2. On the computer to be controlled, open **Receive** and press **Start receiving**.
3. Copy its direct address and one-time PIN.
4. On the controlling computer, open **Connect**, enter the direct address, and press **Open PC controller**.
5. Enter the PIN in the controller window.
6. Approve the visible Windows prompt on the host.
7. Start in Pointer mode. Switch to Control only when the host has enabled mouse and keyboard permission.

## Mobile use

Build the Android project through the included GitHub Actions workflow, or open the Windows direct address in a modern phone browser.

The Android wrapper opens the same responsive controller with native file picking, haptics, full-screen session support, and an improved connection screen.

## Security boundary

This build uses HTTP and is intended only for a trusted LAN or trusted VPN.

Do not expose port `45911` directly to the public internet. This build does not include production TLS, relay infrastructure, unattended access, UAC secure-desktop control, or signed auto-updates.

## Build

### Windows

```powershell
./build-windows.ps1
```

### Android

Run the included **Build Android Controller APK** GitHub Actions workflow. The output artifact is:

```text
LCTRemoteMobile-v0.6-debug-apk/app-debug.apk
```
