# Cursor Architecture — Dexk v1.1

Windows applications interact with one operating-system mouse cursor and one serialized input stream. Dexk therefore exposes two intentionally different collaboration concepts.

## Guide Pointer

Each participant owns an independent virtual pointer maintained in the Dexk session model. The host renders each pointer in a transparent overlay. Guide Pointer events update only that participant's overlay coordinates. A click produces a coloured pulse; it does not click the underlying Windows application and does not move the Windows cursor.

This mode supports several simultaneous independent pointers.

## Control

Only one approved participant can hold the Control lease. Its input is translated into Windows input events and therefore operates the one native system cursor. Other participants remain in Guide Pointer mode.

The Control owner's coloured arrow is hidden by default. An optional preference can display a halo and label around the native cursor. Dexk never presents the halo as a second independently clickable native cursor.

## Why two independently clicking native cursors are not offered

Arbitrary Windows applications are built around the operating system's single cursor and input stream. Simulating two independent click cursors would require application-specific virtualisation or separate desktops rather than ordinary remote control. Dexk does not misrepresent an overlay as a second Windows mouse.
