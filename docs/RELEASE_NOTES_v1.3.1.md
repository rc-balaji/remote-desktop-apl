# Texiol's Dexk v1.3.1 — Windows vet hotfix

## Fixed

- Fixed the Windows GitHub Actions failure from `go vet` at the clipboard code paths.
- Removed direct conversions from Win32 `uintptr` values to Go pointers.
- Clipboard writes now copy UTF-16 data with `RtlMoveMemory`.
- Clipboard reads now use `GlobalSize`, copy into a Go-owned buffer, enforce a 64 MiB safety limit, and decode UTF-16 from that buffer.
- Preserved the local-only Device ID architecture from v1.3.0.

## Validation

- `go test ./...` passed.
- `GOOS=windows GOARCH=amd64 go vet ./...` passed.
- Windows x64 GUI cross-build passed.
