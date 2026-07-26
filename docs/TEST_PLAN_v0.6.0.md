# Test plan — v0.6.0

## PC-to-PC

1. Close all older versions on both computers.
2. Run v0.6 on both PCs.
3. Start receiving on PC A.
4. Open Connect on PC B and launch the controller using PC A's direct address.
5. Enter the PIN and approve on PC A.
6. Confirm PC B sees the desktop.
7. In Pointer mode, move the cursor and verify PC A's physical cursor does not move.
8. Switch to Control mode and verify PC A's physical cursor moves.
9. Test keyboard, wheel, clipboard, file upload, fullscreen, and disconnect.

## Multi-cursor

1. Keep PC B connected in Pointer mode.
2. Connect an Android phone as a second participant.
3. Verify the host shows two different cursor colours and labels.
4. Move both devices alternately.
5. Put only PC B in Control mode.
6. Verify the Android cursor remains separate while PC B controls Windows.
7. Disable collaboration cursors in host Settings and verify overlays disappear.

## Mobile direct touch

1. Use a host display with a different aspect ratio from the phone.
2. Tap all four corners of the visible remote screen.
3. Confirm taps do not trigger when pressing the black letterbox area.
4. Test single tap, double tap, drag, long press, two-finger scroll, pinch zoom, and fit-to-screen.
5. Test the same targets in Trackpad mode.
6. Rotate the phone and repeat.

## Stability

1. Maintain two sessions for one hour.
2. Alternate between static desktop, scrolling browser, video playback, and file transfer.
3. Watch Windows Task Manager for sustained CPU and memory growth.
4. Verify the desktop browser shell remains responsive.
5. Review `%LOCALAPPDATA%\LCTRemoteAssist\engine.log` after testing.
