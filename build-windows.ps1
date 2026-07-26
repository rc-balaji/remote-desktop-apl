param(
  [string]$OutputPath = "dist/Texiol-Dexk-v1.3.1.exe"
)
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $OutputPath) | Out-Null
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"

go test ./...
go vet ./...

# Resource generation runs only on Windows builds. It gives Explorer, the taskbar,
# and SmartScreen consistent Texiol/Dexk product metadata and icons.
go install github.com/tc-hib/go-winres@v0.3.3
go-winres make --in winres/winres.json --out cmd/dexk/rsrc

$commit = (git rev-parse --short=12 HEAD 2>$null); if (-not $commit) { $commit = "local" }
$buildTime = (Get-Date).ToUniversalTime().ToString("o")
$hasReleaseCertificate = -not [string]::IsNullOrWhiteSpace($env:WINDOWS_CERTIFICATE_BASE64)
$channel = if ($env:DEXK_BUILD_CHANNEL) { $env:DEXK_BUILD_CHANNEL } elseif ($hasReleaseCertificate) { "signed-release" } else { "unsigned-evaluation" }
$signed = if ($env:DEXK_BUILD_SIGNED -eq "true" -or $hasReleaseCertificate) { "true" } else { "false" }
$ld = "-H=windowsgui -X main.buildCommit=$commit -X main.buildTime=$buildTime -X main.buildChannel=$channel -X main.buildSigned=$signed"

# Deliberately no UPX, no obfuscation, no -s/-w stripping, no temp extraction,
# no service installation, and no auto-start registration.
go build -trimpath -buildvcs=false -ldflags $ld -o $OutputPath ./cmd/dexk
$hash = (Get-FileHash $OutputPath -Algorithm SHA256).Hash.ToLower()
$hash | Out-File "$OutputPath.sha256" -Encoding ascii
@"
Product: Texiol's Dexk
Version: 1.3.1
Commit: $commit
Build UTC: $buildTime
Channel: $channel
Code signed: $signed
Network mode: Local LAN/VPN only; no relay
Packaging: Standard Go PE; not packed or obfuscated
SHA-256: $hash
"@ | Out-File "dist/BUILD_METADATA.txt" -Encoding utf8
Write-Host "Built $OutputPath"
Write-Host "SHA-256 $hash"
