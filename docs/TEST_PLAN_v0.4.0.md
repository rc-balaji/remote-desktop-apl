# v0.4 test plan

## Required setup

- Two Windows 10/11 PCs for desktop testing.
- One Android 8.0+ phone and one Windows PC for mobile testing.
- Test first on the same Wi-Fi/LAN.
- Use v0.4 on the Windows host; older versions do not expose the Android gateway.

## Windows responsiveness soak

1. Connect Windows-to-Windows.
2. Leave the viewer open for 30 minutes.
3. Continuously move windows, scroll a browser and play a low-motion video.
4. Resize/maximize/restore the viewer repeatedly.
5. Switch Pointer and Control modes 50 times.
6. Send clipboard text and a 100 MB file while moving the mouse.
7. Confirm the UI remains clickable and Windows does not show “Not responding.”
8. Record host/controller CPU and memory every five minutes.

## Android control

1. Start receiving on Windows.
2. Enter the displayed address and PIN in Android.
3. Confirm the Windows approval dialog names an Android controller.
4. Test Direct touch.
5. Switch to Trackpad and test movement, tap, double-click, long-press/right-click and two-finger scroll.
6. Test Space, Enter, Backspace and Esc.
7. Open the Android keyboard and type into Notepad.
8. Send and retrieve clipboard text.
9. Upload a small file, then a 100 MB file.
10. Change Windows permissions during the session and confirm Android updates immediately.
11. Cycle Data saver, Balanced and High detail.
12. Rotate the phone and continue the session.
13. Run for 30 minutes and watch latency, temperature and battery usage.

## Failure tests

- Wrong PIN.
- Host declines approval.
- Wi-Fi disabled mid-session.
- Windows host closed mid-session.
- Android app backgrounded and restored.
- File upload rejected by host.
- Permission revoked during a mouse drag or keyboard input.
- Very slow/hotspot connection.

## Acceptance target for this preview

- No UI-thread hang during a 30-minute LAN test.
- Input remains usable while screen frames are being dropped under load.
- Reconnection works after a network interruption.
- No file is written without visible host approval.
