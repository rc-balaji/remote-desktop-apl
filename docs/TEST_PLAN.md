# Dexk v1.0 test plan

## Windows host

1. Launch Dexk and confirm the Home page renders without “Not Responding”.
2. Start receiving and verify device ID, direct address, PIN, QR, and Copy controls.
3. Leave receiving idle for 60 minutes and monitor CPU, memory, handles, and responsiveness.
4. Approve and decline session requests.
5. Toggle control, clipboard, and file permissions during a session.

## Cursor collaboration

1. Connect two controllers.
2. Keep both in Guide Pointer mode.
3. Move each pointer separately and confirm the Windows cursor does not move.
4. Click in Guide Pointer mode and confirm only a visual pulse appears.
5. Switch controller A to Control and verify it receives the lease.
6. Confirm the overlay changes to a halo/name around the system cursor.
7. Attempt Control from controller B and verify it is rejected without disrupting A.
8. Disconnect A and verify B can acquire Control.

## PC-to-PC

- Connect from another Windows PC using address/PIN and QR scan where camera support exists.
- Validate fit, zoom, fullscreen, keyboard, pointer, control, clipboard, and file upload.

## Android

- Install the signed APK through an internal testing track.
- Verify startup on Android 8 through current target devices.
- Verify all connection content scrolls above three-button and gesture navigation bars.
- Scan the Windows QR and connect.
- Test Touchpad movement, tap, double tap, long press, drag, vertical/horizontal scroll, and three-finger gestures.
- Test Touchscreen absolute mapping at fit and zoomed scales.
- Move, hide, show, and reset the floating pad.
- Rotate the device and test session recovery.

## Soak

- Run one PC controller and one phone controller for at least one hour.
- Record frame rate, capture time, memory growth, connection interruptions, and UI stalls.
