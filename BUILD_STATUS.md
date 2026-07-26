# Build Status — Texiol's Dexk v1.3.1

## Completed

- Local reversible Device-ID codec implemented for Windows and Android.
- One-to-one IPv4 round-trip and formatting-variant tests.
- Local reachability/presence checks.
- Relay source, binaries, settings, and workflows removed.
- Windows and Android version numbers updated.
- Windows signing and Defender-submission workflow added.
- Windows source tests and cross-compilation passed in the build environment.

## Release limitation

The included local EXE is an unsigned evaluation build. A verified Texiol Authenticode certificate is required for trusted public distribution. No code-only change can guarantee that Microsoft Defender or SmartScreen will trust a new unsigned remote-support executable.
