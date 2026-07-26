param(
  [string]$Keystore = "lctremote-release.jks",
  [string]$Alias = "lctremote"
)
$ErrorActionPreference = "Stop"
$storePassword = Read-Host "Choose a strong keystore password"
$keyPassword = Read-Host "Choose a strong key password (may match keystore password)"
& keytool -genkeypair -v -keystore $Keystore -alias $Alias -keyalg RSA -keysize 4096 -validity 10000 -storepass $storePassword -keypass $keyPassword -dname "CN=La Confianza Technologies, OU=Engineering, O=La Confianza Technologies, C=IN"
if ($LASTEXITCODE -ne 0) { throw "keytool failed" }
$base64 = [Convert]::ToBase64String([IO.File]::ReadAllBytes((Resolve-Path $Keystore)))
$base64 | Set-Clipboard
Write-Host "Created $Keystore. Base64 copied to clipboard for ANDROID_KEYSTORE_BASE64."
Write-Host "Create the remaining GitHub secrets: ANDROID_KEYSTORE_PASSWORD, ANDROID_KEY_ALIAS, ANDROID_KEY_PASSWORD."
