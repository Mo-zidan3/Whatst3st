#!/bin/sh
# Push the android/arm64 test binaries to a device and run them there.
# Usage: sh android/scripts/device-run.sh [binary ...]  (default: all five).
# Requires adb in PATH and a device attached with USB debugging on.
# The binaries are compiled with:
#   GOOS=android GOARCH=arm64 CGO_ENABLED=1 \
#   CC=$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android24-clang \
#   go test -c -o <name>.test <pkg>
set -eu
BIN="${WAZZAP_TESTBIN:-/home/z/my-project/download/android-test-binaries}"
cd "$BIN"
if [ $# -eq 0 ]; then
  set -- wa.test sqlstore.test model.test command.test auto.test
fi
for t in "$@"; do
  echo "== $t =="
  adb push "$t" /data/local/tmp/
  adb shell chmod 755 "/data/local/tmp/$t"
  adb shell "cd /data/local/tmp && ./$t" || echo "(some tests failed; see output above)"
done
