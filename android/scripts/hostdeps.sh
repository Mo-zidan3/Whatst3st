#!/bin/sh
# Downloads the -dev debs whose headers/pkg-config files Gio's Linux backends
# need, and extracts them into a local sysroot (no root needed):
#   ${WAZZAP_TOOLS:-/home/z/my-project/tools}/hostdeps
# Then point PKG_CONFIG_PATH and CGO_CFLAGS/CGO_LDFLAGS at it via
# android/scripts/env.sh. Versions match the installed runtime libs (trixie).
# Needed only on the host (linux) regression builds; Android builds use the
# NDK sysroot.
set -eu
: "${WAZZAP_TOOLS:=/home/z/my-project/tools}"
OUT="$WAZZAP_TOOLS/hostdeps"
DL="$WAZZAP_TOOLS/hostdeps-debs"
mkdir -p "$OUT" "$DL"
cd "$DL"

# package version pinned to what is installed right now
grab() { # grab <deb-url> <file>
  if [ ! -f "$2" ]; then
    echo "downloading $2"
    curl -sSL -o "$2" "$1"
  fi
  dpkg-deb -x "$2" "$OUT"
}

# trixie main, matching installed runtime versions
DEB=http://deb.debian.org/debian/pool/main

grab "$DEB/w/wayland/libwayland-dev_1.23.1-3_amd64.deb" libwayland-dev.deb
# libegl-dev is built from the libglvnd source package (pool libg/libglvnd):
grab "$DEB/libg/libglvnd/libegl-dev_1.7.0-1+b2_amd64.deb" libegl-dev.deb
# KHR/khrplatform.h, which EGL's headers include, comes from libgl-dev
# (same libglvnd source):
grab "$DEB/libg/libglvnd/libgl-dev_1.7.0-1+b2_amd64.deb" libgl-dev.deb
grab "$DEB/libx/libxkbcommon/libxkbcommon-dev_1.7.0-2_amd64.deb" libxkbcommon-dev.deb
grab "$DEB/libx/libxcb/libxcb1-dev_1.17.0-2+b1_amd64.deb" libxcb1-dev.deb
grab "$DEB/libx/libxcb/libxcb-shm0-dev_1.17.0-2+b2_amd64.deb" libxcb-shm-dev.deb
# libxkbcommon-x11 is built from the libxkbcommon source package:
grab "$DEB/libx/libxkbcommon/libxkbcommon-x11-dev_1.7.0-2_amd64.deb" libxkbcommon-x11-dev.deb
grab "$DEB/libx/libxcursor/libxcursor-dev_1.2.3-1_amd64.deb" libxcursor-dev.deb
grab "$DEB/libx/libxfixes/libxfixes-dev_6.0.0-2+b4_amd64.deb" libxfixes-dev.deb
# Gio's vulkan backend (internal/vk) needs the loader headers:
grab "$DEB/v/vulkan-loader/libvulkan-dev_1.4.309.0-1_amd64.deb" libvulkan-dev.deb

echo "== extracted into $OUT =="
ls "$OUT/usr/lib/x86_64-linux-gnu/pkgconfig/" | grep -E 'egl|wayland|xkb|xcursor|xfixes' || true
