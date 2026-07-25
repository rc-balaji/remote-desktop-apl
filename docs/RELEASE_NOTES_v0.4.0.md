# Release notes — v0.4.0 Resilient

## Windows stability changes

- Added a size-one compressed-frame handoff queue. The viewer decodes the latest screen state and drops obsolete states.
- Added a dedicated decode worker and coalesced `WM_APP_NEWFRAME` repaint signaling.
- Added a reusable viewer backbuffer to eliminate per-frame full-window GDI bitmap allocation.
- Reduced the default maximum desktop transport width from 2560 to 1920 pixels to control software-JPEG CPU cost while retaining readable detail.
- Added reusable screen-capture GDI objects and image buffers.
- Added sampled static-frame detection, with a forced complete refresh every 1.5 seconds.
- Added adaptive capture pacing between approximately 3 and 10 frames per second according to actual workload.
- Moved permission updates and disconnect network writes away from the UI thread.
- Coalesced remote collaboration-cursor window movements.
- Added mobile-session visibility to the Sessions page.

## Android controller

- Native Android project, minimum Android 8.0/API 26.
- Direct touch and trackpad modes.
- Independent host cursor and local trackpad cursor.
- Tap, double-tap, long-press/right-click and two-finger scroll behavior.
- Software keyboard bridge and dedicated quick keys.
- Clipboard bridge and phone-to-PC file upload.
- Three adaptive quality profiles.
- Latest-frame-only Android decoder queue.
- Bounded control-event sender queue.
- P-256 ephemeral ECDH and AES-GCM mobile transport.

## Still not included

- Hosted global numeric-ID routing.
- STUN/TURN or NAT traversal.
- Regional relay infrastructure.
- Unattended access or Windows service mode.
- Windows UAC/secure-desktop control.
- Ctrl+Alt+Delete injection.
- Multiple monitor selection.
- PC-to-phone file download.
- Signed installers, automatic updates and organization accounts.
- Hardware H.264/AV1 encoding.
