# Release notes — Collaborative v0.6.0

## Desktop experience

The desktop shell now treats outgoing and incoming sessions as separate primary tasks. A controlling PC can launch a dedicated controller from the **Connect** page. The host flow is under **Receive**, while active participants, files, permissions, and diagnostics have dedicated pages.

## Multi-cursor collaboration

Each session receives a unique cursor colour, name label, and interaction mode.

- **Pointer mode:** movement updates only the participant overlay. The physical Windows cursor remains under the host's control.
- **Control mode:** movement and input are applied to Windows only when the host permits mouse and keyboard control.
- Multiple participants are rendered simultaneously.
- The physical host cursor is included in outgoing frames for visual separation.

## Mobile direct touch

Touch coordinates are calculated from the transformed canvas rectangle rather than the whole viewer. Letterboxed areas no longer map to the edges of the remote desktop.

Gestures include:

- tap: left click
- double tap: double click
- drag: left-button drag
- long press: right click
- two-finger vertical gesture: scroll
- pinch: local zoom
- fit-to-screen reset
- trackpad mode for relative movement

## Capture quality

The capture worker now adapts JPEG quality and target cadence based on active session profiles:

- Data Saver: lower bandwidth and lower cadence
- Balanced: standard quality and cadence
- High Detail: higher JPEG quality and faster target cadence

The media pipeline remains latest-frame-only to avoid backlog.
