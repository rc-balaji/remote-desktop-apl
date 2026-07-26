# Dexk v1.0 architecture

## Components

### Windows executable

- Go headless engine
- Local host administration API bound to loopback
- LAN/VPN controller API
- Background screen capture and latest-frame distribution
- Native Windows input adapter using `SendInput`
- Native non-activating collaboration cursor overlay
- Browser-rendered premium host shell and PC controller

### Android controller

- Native Android connection shell
- Google Code Scanner integration
- WebView session surface using the same controller interface as PC
- Native haptics, keyboard bridge, file chooser, and lifecycle integration

## Data flow

```text
Windows capture worker
  → latest encoded frame
  → approved controller session
  → PC browser or Android WebView

Controller input
  → authenticated/rate-limited API
  → Guide Pointer overlay OR exclusive Control lease
  → Windows SendInput only for the lease owner
```

## Back-pressure strategy

- Only the latest frame is retained.
- Slow clients do not create an unbounded historical frame queue.
- Input movement is coalesced in the client.
- UI rendering and input/network operations are separated.

## Android boundary

The phone controls an approved Windows receiver. It does not share the phone screen, receive remote sessions, use MediaProjection, expose AccessibilityService, or generate receiving QR codes.
