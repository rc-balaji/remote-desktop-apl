# Texiol's Dexk v1.3.0 — Local Device ID

- Replaces relay-backed identity with a reversible local IPv4 Device ID.
- Accepts raw, spaced, hyphenated, and `DEXK-` ID formats.
- Adds Luhn typo detection and strict private/shared/link-local IPv4 validation.
- Removes all relay source, binaries, workflows, settings, and documentation from the active release.
- Saved devices use direct local reachability checks.
- Adds transparent Windows build metadata, checksums, Authenticode workflow, and Defender false-positive submission bundle.
- Keeps PC-to-PC and Android-to-PC local connections.
