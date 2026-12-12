#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

tools="${ANDROID_HOME:?Set ANDROID_HOME to your Android SDK}/build-tools/36.0.0"
keys="${XDG_DATA_HOME:-$HOME/.local/share}/termorize/android"
apk=Termorize.apk

./gradlew :app:assembleRelease

# Keep one identity across personal installs and updates. Never overwrite an existing key.
if [[ ! -d "$keys" ]]; then
    (
        umask 077
        mkdir -p "$keys"
        openssl rand -hex 32 > "$keys/password"
        keytool -genkeypair -keystore "$keys/release.p12" -storetype PKCS12 \
            -storepass:file "$keys/password" -alias termorize -keyalg RSA -keysize 3072 \
            -validity 10000 -dname "CN=Termorize Personal"
    )
fi

"$tools/apksigner" sign --ks "$keys/release.p12" --ks-pass "file:$keys/password" \
    --v4-signing-enabled false --out "$apk" app/build/outputs/apk/release/app-release-unsigned.apk
"$tools/apksigner" verify --verbose --print-certs "$apk"
"$tools/zipalign" -c 4 "$apk"
sha256sum "$apk"
node stage-release.mjs "${1:-}"
