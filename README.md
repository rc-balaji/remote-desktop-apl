# LCT Remote Assist v0.5 BrowserShell

A consent-based remote-support prototype designed to eliminate the repeated Windows **Not Responding** failure caused by the previous custom-painted Win32 UI.

## What changed

The Windows executable is now a headless engine. It opens the host dashboard in Microsoft Edge or Chrome **app mode**, so browser rendering is isolated from screen capture, JPEG encoding, network requests, input injection and file transfers.

The controller is responsive HTML/JavaScript served directly by the Windows host. It works from:

- Another Windows, macOS or Linux browser
- Android/iPhone browser
- The included Android WebView companion project

## Working features

- Start/stop receiving
- Copyable direct address, PIN and device ID
- Visible Windows approval for every connection
- Latest-frame-only screen delivery
- Static-screen frame suppression
- Direct-touch and trackpad modes
- Left/right click, wheel, Space, Enter, Backspace and Esc
- Physical and mobile keyboard text input
- Clipboard send/get
- Phone/PC-to-host file upload up to 100 MB
- Immediate permission changes and disconnect
- Sessions, performance metrics and local logs
- Brute-force PIN throttling
- No unattended access, persistence, hidden mode or startup installation

## Run

1. Run `LCTRemoteAssist-BrowserShell-v0.5.0.exe`.
2. Edge/Chrome opens as an application window.
3. Press **Start receiving**.
4. On the controller device, open the shown address such as `http://192.168.1.20:45911`.
5. Enter the PIN and approve the Windows dialog.

## Network boundary

This v0.5 build uses HTTP and is intended only for a **trusted LAN or trusted VPN**. Do not port-forward it or expose port 45911 directly to the public internet.

## Received files and logs

- Files: `%USERPROFILE%\Downloads\LCT Remote Assist`
- Log: `%LOCALAPPDATA%\LCTRemoteAssist\engine.log`

## Build

```powershell
./build-windows.ps1
```

The combined GitHub Actions workflow builds the Windows executable and Android APK artifact.
