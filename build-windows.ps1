$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root
New-Item -ItemType Directory -Force -Path dist | Out-Null
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go test ./...
go build -trimpath -ldflags "-s -w -H=windowsgui" -o "dist/LCTRemoteAssist-Collaborative-v0.6.0.exe" ./cmd/lctremote
Get-FileHash "dist/LCTRemoteAssist-Collaborative-v0.6.0.exe" -Algorithm SHA256
