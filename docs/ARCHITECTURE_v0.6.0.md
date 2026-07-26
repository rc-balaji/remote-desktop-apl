# Architecture — v0.6.0

## Processes and surfaces

The Windows executable is a headless Go engine. It hosts two HTTP surfaces:

- Loopback desktop administration UI on port `45910`
- Trusted-LAN controller UI and session API on port `45911`

Edge or Chrome renders the desktop shell in app mode. Capture, input, session state, file transfer, and HTTP handling remain in the engine.

## Cursor model

Each session stores normalized cursor coordinates, a colour, a label, visibility, pulse timestamp, and mode.

A lightweight click-through Windows overlay runs on a dedicated OS thread. It periodically renders all current participant cursors over the primary display. The capture path uses `CAPTUREBLT`, and the physical Windows cursor is drawn into the captured bitmap before JPEG encoding.

## Media pipeline

- One screen-capture worker
- Static-frame detection
- One latest-frame slot rather than an accumulating queue
- Long-poll frame delivery
- Adaptive quality based on active session preferences
- Browser-side `createImageBitmap` decoding and canvas rendering

## Input pipeline

Pointer movement is coalesced by the controller. Non-movement actions preserve ordering.

The engine handles input based on the participant mode:

- Pointer mode: cursor state and click pulses only
- Control mode: cursor state plus Windows input injection, subject to host permission

## Mobile rendering

The controller canvas uses explicit transform state: scale, pan, and fit scale. Screen coordinates are computed from `getBoundingClientRect()` after transformation, ensuring direct-touch mapping remains accurate after zoom and pan.
