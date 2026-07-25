$ErrorActionPreference = "Stop"
$Output = "LCTRemoteAssist-Resilient-v0.4.0.exe"

$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"

go test ./cmd/lctremote
go build -trimpath -ldflags "-H windowsgui -s -w" -o $Output ./cmd/lctremote
Get-FileHash ".\$Output" -Algorithm SHA256
