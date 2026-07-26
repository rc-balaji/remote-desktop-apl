# Cursor Blink and Multi-Cursor Model

## Blink root cause

The collaboration overlay is a transparent layered topmost Windows window. Earlier builds captured the desktop with `CAPTUREBLT`, which includes layered windows. The overlay was therefore captured inside the outgoing frame and drawn again on top of the next frame, creating a recursive blinking/double-pointer effect.

## v1.2 correction

- The overlay window is marked `WDA_EXCLUDEFROMCAPTURE`.
- Desktop copying uses `SRCCOPY` without `CAPTUREBLT`.
- Guide click pulses are created only by an explicit `pulse` event.
- In Control mode, the coloured guide arrow is hidden unless the host explicitly enables a control-owner halo.

## Independent pointers

Guide Pointer mode supports multiple independent coloured overlay pointers. They can move and highlight locations without moving the Windows cursor.

Windows exposes one native system pointer and one serial input stream for normal desktop applications. Therefore only one approved participant can own Control mode at a time. Other participants remain independent Guide Pointers. Dexk does not claim that two native pointers can simultaneously click arbitrary Windows applications.
