# Build status — v0.6.0

## Windows

- Go source formatting: passed
- `go test ./...`: passed
- Windows amd64 cross-compilation: passed
- Output type: PE32+ Windows GUI, x86-64
- API smoke test: passed
- Two simultaneous sessions with separate cursor colours: passed in the Linux platform test harness
- Pointer-to-Control mode transition: passed in the API test harness

The Windows overlay and real mouse/input behavior require physical Windows testing because this build environment is Linux.

## Android

- Android project generated
- JavaScript syntax validation: passed
- GitHub Actions APK workflow included
- APK not compiled in this environment because Android SDK and Gradle are not installed here
- Physical Android touch testing remains required

## Production readiness

This is an engineering prototype for controlled testing, not a production AnyDesk replacement. It still requires signed releases, security review, crash reporting, sustained Windows/Android soak testing, NAT traversal, relay services, TLS, and a privileged Windows service for advanced system scenarios.
