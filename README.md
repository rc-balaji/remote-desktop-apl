# Texiol's Dexk v1.1.0

**Dexk** is Texiol's consent-based remote workspace application for Windows-to-Windows support and Android-to-Windows control.

This repository contains the complete Windows engine, premium browser-rendered desktop shell, Android controller, QR pairing, cursor collaboration layer, release workflows, source code, brand assets, and product documentation.

## Product directions

| Direction | Availability |
|---|---|
| Windows PC → Windows PC | Supported |
| Android phone → Windows PC | Supported |
| Windows PC → Android phone | Not included |
| Android phone → Android phone | Not included |

The Android application is controller-only. It scans a QR shown by a receiving Windows PC. It does not expose phone screen sharing, MediaProjection, AccessibilityService, Android hosting, unattended access, or a mobile QR generator.

## Cursor model

Windows exposes one actual operating-system cursor. Dexk therefore separates collaboration from control:

- **Guide Pointer:** every participant gets a truly independent coloured overlay pointer. Moving or clicking it never moves the Windows cursor. A click creates a visible guidance pulse.
- **Control:** one approved participant at a time leases the Windows system cursor. The coloured UI becomes a halo and participant label around that cursor instead of drawing a misleading second arrow.
- Other participants remain independent in Guide Pointer mode while one controller owns the control lease.

This eliminates the previous behaviour where a coloured pointer appeared to pull the original cursor.

## v1.1 input, performance and network experience

### Windows

- Original Dexk identity and application icon
- Top navigation: Home, Connect, Receive, Sessions, Files, Settings
- Quick PC-to-PC connection
- Receiving credentials with copy actions and expiring QR pairing
- Active sessions and participant-labelled cursors
- Single-controller lease visibility
- Host-controlled mouse, keyboard, clipboard, and file permissions
- Browser-rendered app shell with background capture/network workers

### Android controller

- Primary QR scanner and manual connection fallback
- Fully scrollable, system-safe connection screen
- **Touchpad mode:** remote preview above a large virtual trackpad, left/right buttons, vertical and horizontal scroll rails
- Two-finger scrolling and long-press right-click
- Three-finger task gestures
- **Touchscreen mode:** full remote canvas with direct touch
- Floating mini touchpad that can be moved, hidden, shown, or reset
- Keyboard, clipboard, file upload, quality, fit-screen, and fullscreen tools


## v1.1 corrections

- Automatic receiver address follows the active routed IPv4 adapter instead of the first private address.
- Settings lists every active adapter and supports a manual override.
- Guide Pointers are independent overlays; the Control owner's coloured arrow is hidden by default.
- Controller preferences add speed, acceleration, per-axis scroll speed/direction, touch behaviour, floating-pad size/opacity, accent and density.
- Capture resolution, FPS and JPEG detail are host-tunable.
- Cursor overlay repainting, frame buffering, mobile movement queues and responsive fitting were optimised.

See [RELEASE_NOTES_v1.1.0.md](docs/RELEASE_NOTES_v1.1.0.md), [CURSOR_ARCHITECTURE_v1.1.md](docs/CURSOR_ARCHITECTURE_v1.1.md), [NETWORK_SELECTION.md](docs/NETWORK_SELECTION.md), and [INPUT_PREFERENCES.md](docs/INPUT_PREFERENCES.md).

## Repository layout

```text
.
├── cmd/dexk/                 Windows engine and embedded desktop/mobile web UI
├── android-controller/       Native Android controller shell
├── brand/                    Dexk logo sources and export sizes
├── docs/design/              Product UX and brand concept boards
├── .github/workflows/        Windows/Android build and direct-release workflows
├── winres/                   Windows icon, manifest, and version metadata
├── scripts/                  Android signing-key helpers
└── dist/                     Locally built release files
```

## GitHub build

Run:

```text
Actions → Build Windows and Android → Run workflow
```

Outputs:

```text
Texiol-Dexk-v1.1.0.exe
Texiol-Dexk-Mobile-v1.1.0.apk
Texiol-Dexk-Mobile-v1.1.0.aab
```

GitHub Actions artifacts are downloaded as archives. For direct raw EXE/APK/AAB downloads, configure permanent release signing and push the tag `v1.1.0`, or run **Publish Direct Release Files**.

## Signing

Evaluation builds may trigger Windows SmartScreen or Android unknown-source warnings. Product distribution requires:

- a verified Authenticode certificate for the Windows executable;
- a permanent Android release keystore or Play App Signing identity;
- the same signing identity for every later update.

The release workflow supports both signing paths through repository secrets.

## Network and security boundary

Dexk v1.1 is intended for a trusted LAN or trusted VPN. Do not expose the local receiver HTTP port directly to the public internet. Every session uses an expiring PIN and a visible host approval request. Sensitive permissions are controlled by the host.

Read [SECURITY.md](docs/SECURITY.md), [CURSOR_MODEL.md](docs/CURSOR_MODEL.md), and [TEST_PLAN.md](docs/TEST_PLAN.md) before wider deployment.
