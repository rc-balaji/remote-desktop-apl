# Build Status — Texiol's Dexk v1.2.0

## Verified in this environment

- `gofmt`: passed
- `go test ./...`: passed
- `go test -race ./...`: passed
- `go vet ./...`: passed
- Device-ID, signed relay registration, relay session, cursor-mode and routed-IP tests: passed
- Java source syntax parse: passed (Android SDK classes are unavailable locally)
- Android XML parsing: passed
- JavaScript syntax checks: passed
- GitHub workflow YAML parsing: passed
- Embedded CSS/JavaScript/logo/icon HTTP smoke tests: passed
- Windows x64 cross-compilation: passed
- Relay Linux AMD64/ARM64 and Windows x64 cross-compilation: passed
- Relay `/healthz` executable smoke test: passed

## Requires GitHub/physical-device validation

- Android release APK/AAB compilation, R8 processing and signature verification
- Windows icon/version resource embedding through `go-winres`
- Authenticode signing with Texiol's certificate
- Two-Windows-device and Android-to-Windows soak tests
- Production relay deployment behind HTTPS

## Local binary note

The included local EXE is a real unsigned Windows GUI executable. This Linux build environment could not download `go-winres`, so the GitHub Windows build is the authoritative artifact for embedded Explorer icon/version resources.
