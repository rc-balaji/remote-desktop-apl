param(
  [Parameter(Mandatory=$true)][string]$ExePath,
  [string]$OutputDirectory = "dist/defender-submission"
)
$ErrorActionPreference = "Stop"
$resolved = Resolve-Path $ExePath
New-Item -ItemType Directory -Force -Path $OutputDirectory | Out-Null
$hash = (Get-FileHash $resolved -Algorithm SHA256).Hash.ToLower()
Copy-Item $resolved (Join-Path $OutputDirectory (Split-Path $resolved -Leaf)) -Force
@"
Product: Texiol's Dexk
Version: 1.3.0
Publisher: Texiol
SHA-256: $hash
Purpose: Consent-based remote support on a trusted local LAN or VPN.

Expected security-sensitive behavior:
- Captures the Windows screen only while the host manually enables receiving.
- Injects mouse/keyboard input only after an 8-digit one-time PIN and a visible host Allow prompt.
- Opens local TCP ports 45910 (loopback dashboard) and 45911 (LAN receiver).
- Does not install a service, scheduled task, auto-start entry, browser extension, driver, or hidden persistence.
- Does not contain a cloud relay, obfuscation, UPX packing, credential collection, or unattended access.
- Sensitive capabilities default to off and remain visible in the host dashboard.

Source repository/build workflow accompanies the release. If Microsoft Defender
misclassifies this clean build, submit this executable and description through
Microsoft Security Intelligence file submission as a software developer.
"@ | Out-File (Join-Path $OutputDirectory "BEHAVIOR_AND_FALSE_POSITIVE_REPORT.txt") -Encoding utf8
$hash | Out-File (Join-Path $OutputDirectory "SHA256.txt") -Encoding ascii
Compress-Archive -Path (Join-Path $OutputDirectory '*') -DestinationPath (Join-Path $OutputDirectory "Texiol-Dexk-v1.3.0-Defender-Submission.zip") -Force
