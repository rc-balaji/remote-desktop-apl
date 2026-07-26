# Universal QR Pairing

The pairing payload uses this custom URI format:

```text
lctremote://pair?a=<encoded-address>&p=<8-digit-pin>&d=<device>&e=<unix-expiry>&target=<windows|android>
```

The QR does not silently establish a session. It transfers an address and short-lived PIN. The receiving device still performs a visible approval step.

## Windows

- Receive page: generates QR.
- Connect page: scans QR with the PC camera when `BarcodeDetector` is supported.
- Fallback: paste the pairing link.

## Android

- Control card: scans receiver QR.
- Android Host card: generates QR after MediaProjection consent.
