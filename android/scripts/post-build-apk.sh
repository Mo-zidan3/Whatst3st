#!/bin/sh
# post-build-apk.sh — Option A of the Android port's manifest/service
# mechanism: gogio cannot declare <service> or POST_NOTIFICATIONS /
# FOREGROUND_SERVICE permissions, so this script takes a gogio-built APK,
# decodes it with apktool, patches AndroidManifest.xml, rebuilds, fixes the
# zip entry compression (targetSdk 30+ requires resources.arsc stored
# uncompressed; keep lib/*.so deflated so the APK stays small), aligns,
# and signs with apksigner.
#
# Usage: sh android/scripts/post-build-apk.sh <in.apk> <out.apk>
#
# Environment (defaults match the dev sandbox):
#   ANDROID_HOME  SDK root (build-tools; 35.0.0 used)
#   APKTOOL_JAR   apktool jar path
#   JAVA          java binary for apktool (needs JDK 11+)
#   KEYSTORE      signing keystore (jks)
#   KEYPASS       its password
set -eu

if [ $# -ne 2 ]; then
	echo "usage: $0 <in.apk> <out.apk>" >&2
	exit 2
fi
IN=$1
OUT=$2
HERE=$(cd "$(dirname "$0")" && pwd)

: "${ANDROID_HOME:=/home/z/my-project/tools/android-sdk}"
: "${APKTOOL_JAR:=/home/z/my-project/tools/apktool/apktool.jar}"
: "${JAVA:=java}"
: "${KEYSTORE:=/home/z/my-project/keys/whatst3t.jks}"
: "${KEYPASS:=$(cat /home/z/my-project/keys/signpass.txt)}"

BT="$ANDROID_HOME/build-tools/35.0.0"
[ -x "$BT/zipalign" ] || { echo "no build-tools in $ANDROID_HOME" >&2; exit 1; }

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

echo "== decode =="
"$JAVA" -jar "$APKTOOL_JAR" d -f -o "$TMP/decoded" "$IN"

echo "== patch manifest =="
python3 "$HERE/patch_manifest.py" "$TMP/decoded/AndroidManifest.xml"

echo "== rebuild =="
"$JAVA" -jar "$APKTOOL_JAR" b -o "$TMP/rebuilt.apk" "$TMP/decoded"

echo "== fix compression =="
# apktool's rebuild choices differ from what the store requires:
#   resources.arsc must be STORED (uncompressed) for targetSdk 30+;
#   lib/*.so stay DEFLATED (the installer extracts them anyway, and the
#   APK stays ~20 MB instead of ~56 MB).
python3 - "$TMP/rebuilt.apk" "$TMP/fixed.apk" <<'EOF'
import sys, zipfile
src, dst = sys.argv[1], sys.argv[2]
with zipfile.ZipFile(src) as zin, zipfile.ZipFile(dst, "w", zipfile.ZIP_DEFLATED) as zout:
    for item in zin.infolist():
        data = zin.read(item.filename)
        if item.filename == "resources.arsc":
            zout.writestr(item.filename, data, compress_type=zipfile.ZIP_STORED)
        else:
            zout.writestr(item.filename, data, compress_type=zipfile.ZIP_DEFLATED)
EOF

echo "== align =="
"$BT/zipalign" -f -p 4096 "$TMP/fixed.apk" "$TMP/aligned.apk"

echo "== sign =="
"$BT/apksigner" sign --ks "$KEYSTORE" --ks-pass "pass:$KEYPASS" \
	--out "$OUT" "$TMP/aligned.apk"
"$BT/apksigner" verify "$OUT" && echo "post-build-apk: $OUT signed and verified"
