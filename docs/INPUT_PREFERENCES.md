# Controller Input Preferences

Open **Preferences** from the desktop session toolbar or the mobile More sheet.

## Pointer

- Speed: 0.5×–4×
- Acceleration: Off, Adaptive, Fast
- Tap to click
- Long-press right click
- Touchscreen drag

Relative movement preserves fractional motion and accumulates pending deltas, so slow finger movements are not lost and fast movements do not feel capped by network round trips.

## Scrolling

Vertical and horizontal axes have separate speed and direction settings. Two-finger gestures and dedicated scroll rails use the same preferences.

## Floating touchpad

The floating pad supports size and opacity controls. Its position is calculated relative to the viewer surface, updated through `requestAnimationFrame`, constrained inside the viewer, and saved locally.

## Appearance

The controller supports multiple accent colours and comfortable/compact control density. Android stores the JSON preference profile in SharedPreferences so it follows the controller across different PC addresses.
