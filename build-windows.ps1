$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root
New-Item -ItemType Directory -Force -Path dist | Out-Null
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"

go test ./...
go install github.com/tc-hib/go-winres@v0.3.3
go-winres make --in winres/winres.json --out cmd/lctremote/rsrc
$commit = (git rev-parse --short=12 HEAD 2>$null); if (-not $commit) { $commit = "local" }
$buildTime = (Get-Date).ToUniversalTime().ToString("o")
$ld = "-H=windowsgui -X main.buildCommit=$commit -X main.buildTime=$buildTime -X main.buildChannel=unsigned-local"
go build -trimpath -buildvcs=false -ldflags $ld -o "dist/LCTRemoteAssist-ControllerOnly-v0.9.2.exe" ./cmd/lctremote
Get-FileHash "dist/LCTRemoteAssist-ControllerOnly-v0.9.2.exe" -Algorithm SHA256
