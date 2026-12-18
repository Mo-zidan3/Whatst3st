#!/usr/bin/env python3
"""patch_manifest.py — add to a decoded AndroidManifest.xml the entries gogio
cannot generate (Option A of the Android port's manifest/service mechanism).

gogio cannot declare <uses-permission> for POST_NOTIFICATIONS or
FOREGROUND_SERVICE*, and it cannot declare a <service>. This script patches
the apktool-decoded manifest. Idempotent: entries already present are left
alone, so it can run repeatedly.

Usage: python3 patch_manifest.py <decoded-manifest-path>
"""
import sys

# What the foreground-service work (Phase 6) needs. dataSync is the closest
# type for a messaging connection that stays alive.
PERMISSIONS = [
    "android.permission.POST_NOTIFICATIONS",
    "android.permission.FOREGROUND_SERVICE",
    "android.permission.FOREGROUND_SERVICE_DATA_SYNC",
    "android.permission.REQUEST_IGNORE_BATTERY_OPTIMIZATIONS",
]

# The service class itself is implemented in Phase 6 (Java glue, built by
# scripts/build-java.sh). A relative name (.WazzapService) resolves against
# the manifest package, so it follows whatever -appid gogio was given.
# Declaring it is safe before the class exists: Android only resolves it
# when something starts it.
SERVICE = (
    '<service android:name=".WazzapService" android:exported="false" '
    'android:foregroundServiceType="dataSync"/>'
)

# The notifications' buttons broadcast to this receiver (its class is in
# internal/androidjni/android-bridge.jar).
RECEIVER = (
    '<receiver android:name=".WazzapReceiver" android:exported="false"/>'
)

def main() -> int:
    if len(sys.argv) != 2:
        print(__doc__, file=sys.stderr)
        return 2
    path = sys.argv[1]
    m = open(path, encoding="utf-8").read()

    changed = False

    # Insert permissions after the opening <manifest ...> line.
    for p in PERMISSIONS:
        if f'android:name="{p}"' in m:
            continue
        idx = m.index(">", m.index("<manifest")) + 1
        m = m[:idx] + f'\n    <uses-permission android:name="{p}"/>' + m[idx:]
        changed = True

    # Insert the service and its receiver as the last children of
    # <application>.
    if "WazzapService" not in m:
        m = m.replace(
            "</application>", f"        {SERVICE}\n        {RECEIVER}\n    </application>")
        changed = True

    if changed:
        open(path, "w", encoding="utf-8").write(m)
    print("patch_manifest: " + ("updated " + path if changed else "already patched " + path))
    return 0

if __name__ == "__main__":
    sys.exit(main())
