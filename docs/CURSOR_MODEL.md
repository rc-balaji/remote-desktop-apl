# Dexk cursor model

## Why independent control cursors cannot all click Windows separately

Windows exposes one desktop input cursor for normal applications. Remote-support software cannot create several independent native OS cursors that simultaneously click arbitrary Windows applications as different users.

Dexk uses two explicit modes instead of presenting a misleading duplicate cursor.

## Guide Pointer mode

- Every participant has a unique colour and name.
- Cursor position is maintained inside Dexk's collaboration overlay.
- `move_abs`, `move_rel`, button, and pulse messages update only the overlay.
- No `SendInput` call is made.
- A click produces a pulse but does not activate the application underneath.
- Multiple Guide Pointers can operate simultaneously and independently.

## Control mode

- The host must enable mouse and keyboard control.
- Only one session can acquire the control lease at a time.
- Input from the lease owner is applied through Windows `SendInput`.
- Dexk draws a colour halo and participant label around the real cursor.
- It does not draw another arrow on top of the real cursor.
- A second participant receives a clear “control is in use” response and remains in Guide Pointer mode.

## Lease release

The control lease is automatically released when:

- the participant switches to Guide Pointer;
- the session disconnects or expires;
- receiving is stopped;
- the host disables control permission.

This model supports real multi-participant collaboration while accurately representing the Windows input limitation.
