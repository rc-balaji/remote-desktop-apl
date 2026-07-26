#!/usr/bin/env bash
set -euo pipefail
KEYSTORE="${1:-dexk-release.jks}"
ALIAS="${2:-dexk}"
read -rsp "Choose a strong keystore password: " STORE_PASS; echo
read -rsp "Choose a strong key password: " KEY_PASS; echo
keytool -genkeypair -v \
  -keystore "$KEYSTORE" -storepass "$STORE_PASS" \
  -alias "$ALIAS" -keypass "$KEY_PASS" \
  -keyalg RSA -keysize 4096 -validity 10000 \
  -dname "CN=Texiol, OU=Engineering, O=Texiol, C=IN"
base64 -w 0 "$KEYSTORE" > "$KEYSTORE.base64.txt"
printf '\nCreated %s and %s.base64.txt\n' "$KEYSTORE" "$KEYSTORE"
printf 'Add the Base64 content and passwords as GitHub Actions secrets.\n'
