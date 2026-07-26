# Saved Computers and Presence

Windows and Android store recently used Device IDs/direct addresses locally on that device.

For Device IDs:

- `online` means the receiver sent a valid signed heartbeat to the configured relay within the presence window.
- `offline` means no current heartbeat was found.
- Selecting a saved computer pre-fills the connection target for quick reconnect.

No address book or recent-connection list is uploaded by the client. Presence queries contain only the numeric Device ID.
