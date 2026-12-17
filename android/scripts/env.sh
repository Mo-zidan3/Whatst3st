#!/bin/sh
# Common environment for the WazzapClients Android port build. Source this:
#   . android/scripts/env.sh            (cross-build safe: Go + Android SDK)
#   . android/scripts/env.sh host       (ALSO host sysroot flags for Gio's
#                                        Linux backends; never use `host` when
#                                        cross-building for android: the
#                                        x86_64 -L paths break NDK lld).
# Paths default to the dev-sandbox layout; override with env vars first.
: "${WAZZAP_TOOLS:=/home/z/my-project/tools}"
: "${WAZZAP_GOPATH:=/home/z/go}"

export GOROOT="$WAZZAP_TOOLS/go"
export GOPATH="$WAZZAP_GOPATH"
export GOMODCACHE="$GOPATH/pkg/mod"
export GOCACHE="${GOCACHE:-$HOME/.cache/go-build}"
export PATH="$GOROOT/bin:$GOPATH/bin:$PATH"

# Set REPO to this script's grandparent directory.
REPO=$(cd "$(dirname "$0")/../.." && pwd)
export REPO

export ANDROID_HOME="${ANDROID_HOME:-$WAZZAP_TOOLS/android-sdk}"
export ANDROID_NDK_HOME="${ANDROID_NDK_HOME:-$ANDROID_HOME/ndk/26.1.10909125}"
# android/arm64 CGO cross compiler (NDK clang wrapper, min API 24)
export ANDROID_CC="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android24-clang"

if [ "${1:-}" = "host" ]; then
  # Host-build sysroot with the -dev files (headers/.pc) that Gio's Linux
  # backends need; the build machine may have only the runtime libs.
  # See android/scripts/hostdeps.sh.
  HOSTDEPS="$WAZZAP_TOOLS/hostdeps"
  export PKG_CONFIG_PATH="$HOSTDEPS/usr/lib/x86_64-linux-gnu/pkgconfig"
  export PKG_CONFIG_LIBDIR="$PKG_CONFIG_PATH:/usr/lib/x86_64-linux-gnu/pkgconfig:/usr/share/pkgconfig"
  # test binaries link against the sysroot's libEGL.so.1 etc.; the loader
  # needs to find them at runtime too
  export LD_LIBRARY_PATH="$HOSTDEPS/usr/lib/x86_64-linux-gnu${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
  export CGO_CFLAGS="-I$HOSTDEPS/usr/include"
  # -rpath-link lets ld resolve DT_NEEDED chains (libxkbcommon-x11 needs
  # libxcb-xkb) of the sysroot's .so files without hardcoding rpaths.
  export CGO_LDFLAGS="-L$HOSTDEPS/usr/lib/x86_64-linux-gnu -L/usr/lib/x86_64-linux-gnu -Wl,-rpath-link,$HOSTDEPS/usr/lib/x86_64-linux-gnu -Wl,-rpath-link,/usr/lib/x86_64-linux-gnu"
fi
