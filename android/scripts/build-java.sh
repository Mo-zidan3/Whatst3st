#!/bin/sh
# build-java.sh — compiles the Android port's Java bridge (the classes
# internal/androidjni/java holds) against the platform's android.jar and
# packs them into internal/androidjni/android-bridge.jar, beside the Go
# package that calls them. gogio picks the jar up from there and packs it
# into the APK's classes.dex.
#
# Usage: sh android/scripts/build-java.sh
# Environment (defaults match the dev sandbox):
#   ANDROID_HOME  SDK root
#   JAVA_HOME     a JDK (javac)
set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
: "${ANDROID_HOME:=/home/z/my-project/tools/android-sdk}"
: "${JAVA_HOME:=/home/z/my-project/tools/jdks/jdk-21.0.13.1+2}"

SRC="$HERE/../../internal/androidjni/java"
JAR="$HERE/../../internal/androidjni/android-bridge.jar"
PLATFORM="$ANDROID_HOME/platforms/android-35/android.jar"
[ -f "$PLATFORM" ] || { echo "no $PLATFORM (sdkmanager 'platforms;android-35')" >&2; exit 1; }
JAVAC="$JAVA_HOME/bin/javac"

OUT=$(mktemp -d)
trap 'rm -rf "$OUT"' EXIT

"$JAVAC" -source 8 -target 8 -Xlint:-options -bootclasspath "$PLATFORM" \
	-d "$OUT" "$SRC"/*.java

rm -f "$JAR"
"$JAVA_HOME/bin/jar" cf "$JAR" -C "$OUT" .
echo "built $JAR:"
unzip -l "$JAR" | awk 'NR>3 && $4 {print "  " $4}'
