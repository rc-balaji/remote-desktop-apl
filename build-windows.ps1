$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root
New-Item -ItemType Directory -Force -Path dist | Out-Null
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"

go test ./...
go install github.com/tc-hib/go-winres@v0.3.3
go-winres make --in winres/winres.json --out cmd/dexk/rsrc
$commit = (git rev-parse --short=12 HEAD 2>$null); if (-not $commit) { $commit = "local" }
$buildTime = (Get-Date).ToUniversalTime().ToString("o")
$hasReleaseCertificate = -not [string]::IsNullOrWhiteSpace($env:WINDOWS_CERTIFICATE_BASE64)
$channel = if ($env:DEXK_BUILD_CHANNEL) { $env:DEXK_BUILD_CHANNEL } elseif ($hasReleaseCertificate) { "signed-release" } else { "unsigned-evaluation" }
$signed = if ($env:DEXK_BUILD_SIGNED -eq "true" -or $hasReleaseCertificate) { "true" } else { "false" }
$relayUrl = if ($env:DEXK_RELAY_PUBLIC_URL) { $env:DEXK_RELAY_PUBLIC_URL } else { "https://relay.dexk.example" }
$ld = "-H=windowsgui -X main.buildCommit=$commit -X main.buildTime=$buildTime -X main.buildChannel=$channel -X main.buildSigned=$signed -X main.defaultRelayURL=$relayUrl"
go build -trimpath -buildvcs=false -ldflags $ld -o "dist/Texiol-Dexk-v1.2.0.exe" ./cmd/dexk
Get-FileHash "dist/Texiol-Dexk-v1.2.0.exe" -Algorithm SHA256
