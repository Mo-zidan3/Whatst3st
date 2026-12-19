# WazzapClients Android port — build from scratch

Linux host, no root. Toolchain: Go 1.27.5, Android SDK (platform-35,
build-tools 35.0.0, NDK 26.1.10909125), gogio v0.10.3, apktool 2.11.1,
a JDK 21 (javac).

1. Clone this repo, checkout `android-port`.
2. `sh patches/apply.sh` (builds third_party/; run again when a patch
   or pinned version changes).
3. Host sysroot for Gio's Linux backends: `sh android/scripts/hostdeps.sh`
   (re-extracts the -dev debs; also extract `libegl-mesa0` + `libgles2`
   debs into the same sysroot for the headless renderer used by
   cmd/screenshot).
4. Environment: `. android/scripts/env.sh` (plain: Go + SDK paths, safe
   for cross-builds); `. android/scripts/env.sh host` additionally sets
   the host sysroot flags — never with `env.sh` alone when cross-building.
5. Java bridge: `sh android/scripts/build-java.sh` (javac against
   platforms/android-35/android.jar -> internal/androidjni/
   android-bridge.jar; the committed jar is what the APK packs).
6. Regression battery (host): `go build ./... && go vet ./... &&
   gofmt -l cmd internal && go run ./cmd/notices -check &&
   GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./... &&
   go test -count=1 -timeout 20m ./...` (baseline 28 ok / 0 FAIL).
7. Android cross-build: `. android/scripts/env.sh && GOOS=android
   GOARCH=arm64 CGO_ENABLED=1 CC=$ANDROID_CC go build ./...` and
   `go vet ./cmd/wazzap/...`.
8. Keystore: `keytool -genkeypair -keystore <k.jks> -alias wazzap
   -keyalg RSA -keysize 2048 -validity 10950` (never commit it).
9. APKs: `gogio -target android -arch arm64 -minsdk 26 -targetsdk 35
   -appid com.whatst3t.wazzap -version 0.1.0.1 -signkey <k.jks>
   -signpass <p> -o raw.apk ./cmd/wazzap` then
   `sh android/scripts/post-build-apk.sh raw.apk out.apk`
   (apktool decode -> patch AndroidManifest.xml: permissions +
   <service> + <receiver> -> rebuild -> resources.arsc stored ->
   zipalign -> apksigner). Demo APK: same, with `-demo` as a trailing
   run argument (not -X).
10. Phone screenshots: `go run ./cmd/screenshot -phone -out <dir>
    -scale 2` (needs the EGL sysroot from step 3; surfaceless llvmpipe).
11. On-device test binaries: `GOOS=android GOARCH=arm64
    CGO_ENABLED=1 CC=$ANDROID_CC go test -c -o <name>.test <pkg>`,
    push with `sh android/scripts/device-run.sh`.

See android/TESTING_ON_DEVICE.md, android/KNOWN_LIMITATIONS.md, and
android/PROGRESS.md (the full work log).

## Phone screenshots

android/screens/ holds the single-pane mobile layout as rendered by the
headless renderer (cmd/screenshot -phone; 360x800 and 412x915, light and
dark):

- [phone-360x800-list-light](screens/phone-360x800-list-light.png) /
  [dark](screens/phone-360x800-list-dark.png) — the chat list
- [phone-360x800-chat-light](screens/phone-360x800-chat-light.png) /
  [dark](screens/phone-360x800-chat-dark.png) — a chat
- [phone-360x800-arabic-dark](screens/phone-360x800-arabic-dark.png) —
  Arabic text, right-anchored by the RTL fix
- [phone-360x800-login-dark](screens/phone-360x800-login-dark.png),
  [phone-360x800-pair-dark](screens/phone-360x800-pair-dark.png) — the
  QR and phone-number pairing logins
- 412x915: [list](screens/phone-412x915-list-light.png),
  [chat](screens/phone-412x915-chat-light.png) light/dark

These are host-rendered previews of the layout, not device
screenshots; regenerate with
`go run ./cmd/screenshot -phone -out <dir> -scale 2`.
