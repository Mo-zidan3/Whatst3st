# WazzapClients Android port — progress log

Working branch: `android-port` (pushed to github.com/Mo-zidan3/Whatst3st, branch `android-port`).
Upstream base: Chomosuke9/WazzapClients @ fec37aa. This file is updated after every
completed step. A copy lives in the repo at `android/PROGRESS.md`.

## Rules in force (from the task owner)

- Phased work; host regression after every phase (build, vet, gofmt, notices, windows
  build, full test suite; baseline 28 ok / 0 FAIL).
- Android changes additive and isolated (`android` build tags, `*_android.go` files,
  minimal shared-file edits). `GOOS=android` implies `linux`/`unix` build tags, so any
  desktop file constrained only by `linux`/`unix` must become `linux && !android` with
  the `_other.go` stub widened.
- Never edit third_party/ directly (patches/ only). Never commit third_party/ or
  keystores/tokens/session DBs. Stage files by name; no `git add -A`.
- No WebView/Electron/wrapping the desktop binary; keep memory low.
- No real WhatsApp account, no WhatsApp servers during development.
- No device: every Android-runtime behaviour is "compiled, unverified on device".
- Disk is scarce (rootfs quota ~9.9G; see housekeeping notes). Clean go build cache
  when free space drops below 1 GB.
- The original ANDROID_PORT_SPEC.md was outside the worktree and was lost in the
  sandbox wipe; the authoritative phase instructions are the owner's handoff message
  (Phases 2-8 + pre-approved decisions, all logged below).

## Pre-approved decisions (do not block on them)

- UI toolkit stays Gio. IME/Arabic-RTL input recorded as an owner-test risk.
- SQLite stays modernc.org/sqlite (compiles for android/arm64, pure Go).
- Manifest/service: Option A — gogio APK + scripts/post-build-apk.sh (apktool decode,
  patch AndroidManifest.xml, rebuild, zipalign, apksigner sign).
- Java glue: .java under internal/<pkg>/ compiled with javac against
  platforms/android-35/android.jar, .jar committed beside the Go file,
  scripts/build-java.sh regenerates. Prove the Go<->Java bridge with a minimal call
  first. Read the pinned Gio (third_party/gio) for the JVM/Context mechanism; do not
  guess (pinned version: v0.10.3 + patches/gio.patch).
- minSdk 26, targetSdk 35. Permissions via gioui.org/app/permission/* where present.
- ffmpeg/parec/arecord/whisper-cli not bundled. Voice notes via MediaRecorder
  (OGG/Opus, API 29+; feature-gate below API 29). ffmpeg-dependent features
  (animated/sound stickers, transcription, status share-card videos) disabled cleanly
  on Android ("not supported on Android", never a crash).
- Data dir: app.DataDir() on Android wired through the existing -data flag logic.
- Login: phone-number pairing code screen (wa.Backend.PairPhone, internal/wa/paircode.go).
- Release signing: keystore in /home/z/my-project/keys/ (never in repo), passed with
  gogio -signkey/-signpass.
- Licensing: MPL-2.0 source, executables GPLv3 via libsignal. THIRD_PARTY_NOTICES.md
  kept accurate; add an Android section if new third-party code arrives.

## Environment (rebuilt/recovered after sandbox wipe)

- Sandbox state found on startup (2026-12-18): toolchain from the previous session
  survived under /home/z/my-project: tools/go (go1.27.5), tools/android-sdk
  (cmdline-tools, platform android-35, platform-tools, NDK 26.1.10909125),
  tools/hostdeps (Gio Linux backend sysroot), src/WazzapClients (branch android-port
  @ 46f9c3c, clean), scripts/{env,hostdeps,device-run}.sh, logs/ (phase 1 baseline
  runs), download/android-test-binaries/ (5 test binaries + README).
- Disk: rootfs quota 9.9G, arrived at 17M free. Freed 1.7G by `go clean -cache`
  (browser caches in the image layer cannot be freed). Rule: re-clean below 1 GB.
- JDK: openjdk 21 JRE present; javac missing -> `apt-get install
  openjdk-21-jdk-headless` when Java compilation starts (Phase 6). SDK build-tools
  (apksigner/zipalign) not yet installed -> install with Phase 3 via sdkmanager.
- No /dev/kvm: no emulator attempts.

## Phase 0-1 recap (from surviving artifacts; completed and approved by owner)

- Baseline host test suite passed: 28 ok / 0 FAIL, EXIT=0
  (logs/host-test-baseline12.log, 2026-12-17 21:12).
- One commit on android-port above upstream fec37aa:
  46f9c3c "Guard malloc_trim with __GLIBC__ so the Linux video backend builds against
  bionic (android/arm64 NDK)" (internal/video/video_linux.go).
- android/arm64 compile-level builds of ./internal/{wa,model,command,auto} + hypermeow
  sqlstore succeeded; test binaries kept in download/android-test-binaries/
  (wa.test, sqlstore.test, model.test, command.test, auto.test; NDK r26b, min API 24).
- Repo pushed to Mo-zidan3/Whatst3st (main then android-port) on 2026-12-18;
  first push of both branches OK.

## Work log (newest last)

### 2026-12-18

1. Recovery + recon: verified toolchain, repo, artifacts (above). Disk freed to 1.7G.
2. Read AGENTS.md (1533 lines) and CLAUDE.md in full. Commit rules noted.
3. Added remote `mine` -> github.com/Mo-zidan3/Whatst3st. Pushed main, then
   android-port (both created on the remote). Token handled via GITHUB_TOKEN env var
   with an ephemeral credential helper; never stored in any file or config.
4. This file + android/scripts/{env.sh,hostdeps.sh,device-run.sh} committed for
   survivability (repo copies parameterized; sandbox masters keep absolute paths).

## Phase 2: build tags and stubs (completed 2026-12-18 UTC)

Goal: `GOOS=android GOARCH=arm64 CGO_ENABLED=1 go build ./...` and
`go vet ./cmd/wazzap/...` pass for the whole module, with desktop-only
subsystems cleanly stubbed for Android (ErrUnsupported-style, never panic).

Commands run and real results:

- Found and fixed a build-environment bug first: env.sh's host CGO_LDFLAGS
  (x86_64 -L dirs) leaked into android links and made NDK lld fail with
  "ld.lld: error: --fix-cortex-a53-843419 is only supported on AArch64
  targets" (reproduced on a minimal cgo program: with the flags it fails,
  without them it links). env.sh restructured: plain = Go + Android only;
  `env.sh host` = host sysroot flags. Repo copy updated to match.
- Tag edits (scripts/tag-edits.py, exact-match replacements, verified by
  grep):
  - narrowed with `&& !android`: internal/desktop/{desktop,tray,devices,
    drop,idle}_linux.go (+ 2 _test.go), notify/notify_linux.go,
    video/video_linux.go (+ test), desktop/theme_other.go,
    filepick/{portal.go,portal_test.go,filepick_other.go},
    osclip/osclip_other.go, camera/camera_other.go,
    record/record_unix.go (`(linux && !android) || freebsd || openbsd || netbsd`).
  - widened with `|| android`: desktop/{desktop,devices,idle}_other.go,
    desktop/drop_other.go, notify/notify_other.go, record/record_other.go,
    video/video_other.go (`!windows && (!(linux && cgo) || android)`).
- New android stubs: internal/ui/window_android.go (app.AndroidViewEvent,
  returns its View handle), desktop/theme_android.go (systemDark: no
  preference yet), filepick/filepick_android.go (open -> ErrUnsupported,
  SAF comes in Phase 7), osclip/osclip_android.go (nil/false/ErrUnsupported
  until Phase 7), camera/camera_android.go (launch -> ErrUnsupported).
- Left working on android as-is (verified valid, not desktop glue):
  memtrim_linux.go (malloc_trim already __GLIBC__-guarded; /proc reads are
  valid on Android), mapfile/offheap/translate mem (mmap syscalls, work on
  bionic), cmd/wazzap/term_linux.go (headless only), cmd/memprobe (dev tool).
- transcribe needs no stub: engineFile() looks up engines[GOOS/GOARCH],
  has no android entry, so Supported() is false and the UI gates on it
  (host.go:111) - transcription stays cleanly off with zero downloads.
- Sticker anim/sound and record: exec.LookPath("ffmpeg")/parec gating
  returns clean errors (ErrNoFFmpeg / ErrUnsupported via the widened
  record_other.go with supported=false).

Verification (all real exit codes, logs in /home/z/my-project/logs/):

- android: `GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC=$ANDROID_CC go
  build ./...` -> exit 0; `go vet ./cmd/wazzap/...` -> exit 0.
- host linux: `go build ./...` -> exit 0; `go vet ./...` -> exit 0;
  `gofmt -l cmd internal` -> clean (note: upstream's window_linux.go
  shipped with spaces; now tabbed); `go run ./cmd/notices -check` -> exit 0.
- windows: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` -> 0.
- full suite: `go test -count=1 -timeout 20m ./...` -> TEST_EXIT=0,
  28 ok, 0 FAIL (baseline preserved).
- Disk: went to 307M mid-phase (build cache); cleaned with go clean -cache,
  currently ~0.9G free; rule: clean below 1G before big builds.

Everything Android-runtime here is "compiled, unverified on device".

## Phase 3: APK pipeline (completed 2026-12-18 UTC)

Toolchain added: gogio (`go install gioui.org/cmd/gogio@v0.10.3`, matching the
pinned Gio since patches/gio.patch does not touch gogio), SDK build-tools
35.0.0 (aapt2, d8, zipalign, apksigner via sdkmanager), apktool 2.11.1
(direct release URL; the GitHub API was rate-limited), Temurin 21 JDK
tarball (javac for gogio's Java glue; apt needs root we don't have).
Keystore: /home/z/my-project/keys/whatst3t.jks (RSA 2048, alias wazzap,
password in keys/signpass.txt; both outside the repo).

Build (appid com.whatst3t.wazzap, version 0.1.0.1, minSdk 26, targetSdk 35,
arm64, icon extracted from installer/wazzap.ico into cmd/wazzap/appicon.png):

    gogio -target android -arch arm64 -minsdk 26 -targetsdk 35 \
      -appid com.whatst3t.wazzap -version 0.1.0.1 \
      -signkey keys/whatst3t.jks -signpass ... -o <raw>.apk ./cmd/wazzap
    # demo variant: same + run argument "-demo" (gogio injects it via
    # -X gioui.org/app.extraArgs=-demo; verified present in the demo .so
    # and absent from the normal one)
    sh android/scripts/post-build-apk.sh <raw>.apk <final>.apk

Option A manifest patching (android/scripts/post-build-apk.sh +
patch_manifest.py): apktool decode -> add POST_NOTIFICATIONS,
FOREGROUND_SERVICE, FOREGROUND_SERVICE_DATA_SYNC permissions and
<service .WazzapService exported=false foregroundServiceType=dataSync>
(idempotent) -> apktool build -> python zip rewrite that STOREs
resources.arsc (targetSdk 30+ requirement) and keeps lib/*.so DEFLATED
(APK stays ~19 MB instead of 56) -> zipalign -f -p 4096 -> apksigner
sign+verify.

Verification (aapt/apksigner on the final artifacts):
- badging: package com.whatst3t.wazzap versionCode 1 versionName 0.1.0.1,
  sdkVersion 26, targetSdkVersion 35, native-code arm64-v8a,
  launchable org.gioui.GioActivity, label Wazzap.
- permissions: INTERNET + the three added.
- service present under <application>, exported=false.
- resources.arsc Stored (1836 bytes), lib/arm64-v8a/libgio.so Deflated.
- apksigner verify: Signer CN=Whatst3t, OU=Android Port, O=Whatst3t, C=EG,
  SHA-256 20dc90a0bad3e98e0b5e9e7bc17dff705e9d53ea3ec0b9522064aaa16f09d7a8.

Artifacts in /home/z/my-project/download/ (SHA-256 in logs/apk-sha256.txt):
- wazzap.apk       19387665 bytes
  142953319071fe769569a8529cc366f26536ec039fc7cd4d3c840efb6ce03fd3
- wazzap-demo.apk  (same pipeline, -demo run argument)
  b4b3fbe099cb7c4ac095bf85cf4e816e35abd3607df39e708866ddf5c38a1aa5

Phase 3 host regression (no Go code changed since Phase 2's green run;
run anyway per rules): go build, go vet, gofmt, notices -check,
GOOS=windows build, and go test -count=1 -timeout 20m ./... all pass:
28 ok, 0 FAIL.

Disk notes (important for later phases):
- /tmp/my-project (3.3 GB) is a root-owned snapshot the platform made at
  the session handoff (21:13); as user z it cannot be deleted. Treat ~1.1 GB
  as the real clean-cache free space ceiling.
- The Temurin JDK (346 MB) was removed after the APK builds to fit the
  test battery; Phase 6 re-downloads it before the Java glue work
  (~190 MB, ~5 min).
- The Go build cache is cleaned between heavy steps (below 1 GB rule).
- The host battery peaks at ~1.4 GB of build cache; windows crossbuild
  (~400 MB) is run separately after a cache clean.

## Phase 4: mobile UI (completed 2026-12-18 UTC)

Implemented (internal/ui/mobile.go and small additive edits):

- Single-pane navigation under 700 dp window width (singlePaneMaxW):
  layoutMain calls layoutMobilePane instead of layoutSplit; the
  conversation (with info panel, search, Message info over it) covers
  the card, otherwise the list column does. The rail stays (it is the
  page navigation; a bottom-tab rewrite was judged too invasive for v1).
  Desktop layout unchanged above the threshold (u.narrow checks
  u.winWidth, set every frame).
- System back button: Gio's Android back arrives as key.NameBack
  (app/os_android.go onBack), handled in update() like Esc: u.escape()
  backs out of the topmost overlay, then the search, then the open chat
  - which on a phone returns from the conversation to the list.
- System insets/edge-to-edge: Gio delivers Android 15 insets via
  FrameEvent.Insets (app.Insets); host.go stores them in u.insets and
  layoutWindow draws the frame background full-bleed but offsets and
  shrinks the content to the safe area.
- Soft keyboard: gogio's manifest already sets
  android:windowSoftInputMode=adjustResize (verified with aapt).
- Long-press menus: pressArea (popup.go) arms a touchHold (mobile.go)
  on a touch press; held 500 ms without moving past 10 dp it fires as a
  right-click and opens the same menu, at the same spot, everywhere
  right-click works today (chat rows, messages, channels, the send
  button, emoji tones). The menu's scrim never saw the press, so the
  touch's release can't click anything under it (verified); the row's
  own click is cancelled by the scrim's occlusion. Mouse behavior is
  unchanged (arming checks e.Source == pointer.Touch).
- Touch targets: menu rows 42 -> 48 dp (u.menuRowH) and rail buttons
  42 -> 48 dp (u.touchBtnSz) when narrow.

Rendering aid:

- cmd/screenshot -phone renders 360x800 and 412x915, light and dark,
  list and conversation, plus an Arabic chat (phone.go).
- internal/mock arabic.go adds an Arabic demo chat behind
  WAZZAP_DEMO_ARABIC=1 (off by default; the tests' demo data is
  unchanged).
- internal/ui/fonts.go LoadArabicFont loads a font with Arabic glyphs
  for headless machines that have none (Noto Naskh Arabic, OFL, in
  internal/ui/testdata; not bundled in the app - a phone's system fonts
  have Arabic).

Headless rendering on this GPU-less sandbox: llvmpipe software GL via
GLVND EGL. Needed libegl-mesa0 + libgles2 (GLVND) debs extracted into
tools/hostdeps, then EGL_PLATFORM=surfaceless,
LIBGL_ALWAYS_SOFTWARE=1 and
__EGL_VENDOR_LIBRARY_DIRS=hostdeps/usr/share/glvnd/egl_vendor.d.

Verification:

- Unit tests (internal/ui/mobile_test.go, all passing):
  TestSinglePane (taps a chat at 360x800 -> rightPaneOpen; key.NameBack
  -> back to the list; 1100dp stays two-column), TestLongPress (touch
  press -> 600 ms -> menu opens, the chat is NOT opened, the release
  neither clicks nor closes the menu), TestMobileInsets (insets 30/20/4/4
  at 412x915 with a conversation, no panic, conversation stays open).
- Full suites: internal/ui + internal/mock go test green; whole-module
  go test -count=1 -timeout 20m ./... -> 28 ok, 0 FAIL.
- Screenshots: 9 PNGs in download/screens/ (360x800, 412x915; light,
  dark; list, chat, arabic) rendered at scale 2; pixel-stat checked
  (no blanks) and vision-checked:
  - list: rail + chat list, single pane, no glitches.
  - conversation: fills the width beside the rail, header (name
    truncated at this width), doodle wallpaper, bubbles, composer -
    all intact.
  - Arabic: real connected script, correct bidi word order, layout
    intact. ONE REAL ISSUE FOUND: paragraphs are left-anchored and long
    RTL lines clip at bubbles' left edge - RTL paragraph anchoring in
    label/styledtext needs work; recorded as a KNOWN_LIMITATION and an
    owner-test item (matches the pre-approved IME/Arabic-RTL risk).
- Host regression: build, vet, gofmt, notices -check, windows build,
  android/arm64 build + go vet ./cmd/wazzap/... all pass.

## Phase 5: backend wiring (completed 2026-12-18 UTC)

- Data directory: cmd/wazzap's defaultDataDir split per platform
  (datadir_android.go uses app.DataDir() - the app's private files
  directory, read from the Activity's Context; it returns (string, error)
  and panics only before main, while flag defaults are built inside main.
  datadir_other.go keeps os.UserConfigDir). Session persistence follows:
  accounts and wazzap.db live under it through the existing -data logic,
  untouched.
- Pairing-code login (internal/ui/loginpair.go): the login card's right
  side is layoutCodePane - the QR code or, in its place, the phone-number
  form ("Link with phone number instead" / "Scan the QR code instead").
  The form takes an international number (tel keyboard hint), asks the
  backend's model.PhonePairer (wa.Backend.PairPhone, blocking, on a
  goroutine; result handed over under a mutex + window.Invalidate) and
  shows the code big with the four steps for typing it in on the phone.
  On a narrow window the login screen is a scrolling one-column page
  (u.scrollList) - the card, with the QR beside the steps, doesn't fit;
  the phone-number form stacks the button under the field. Desktop card
  unchanged.
- Lifecycle: the pinned Gio's events are already handled - ConfigEvent
  (focus/maximize, host.go), DestroyEvent (windowEvent returns closed;
  ui.Run ends, main returns), AndroidViewEvent (ui/window_android.go).
  On Android an Activity destroy ends the process; the service (Phase 6)
  will carry the connection on. Rotation does not recreate the Activity:
  gogio's manifest declares the configChanges.
- Self-update is inert on Android by construction: only version-tagged
  builds update, and the APK builds pass no -X main.version. desktop
  link registration is stubbed ErrUnsupported (Phase 2).
- memprobe is a Windows/Linux benchmark tool; its build tag is now
  (windows || linux) && !android with an android stub main, so
  GOOS=android go build ./... stays green (its android link also crashed
  lld with a bus error, an unrelated resource limit).

Verification: TestPairLogin (phone-size frames, form opens, the mock's
  PairPhone returns a code, the code state shows, no panic) passes;
  internal/ui + internal/mock + cmd/... tests green; whole-module host
  suite 28 ok, 0 FAIL; go build, go vet, gofmt, notices -check, windows
  build, android/arm64 build + go vet ./... all pass.
- Screenshots: phone-360x800-login-dark.png and -pair-dark.png added to
  download/screens/; vision-verified - the pair form shows the field, the
  Get code button, the WAZZ-DEMO code in a big box, the four steps and the
  QR toggle, nothing clipped (the first pass clipped; the narrow login
  was redesigned as a scrolling page after the vision check caught it).

## Phase 6: foreground service and notifications (completed 2026-12-18 UTC)

Java bridge (internal/androidjni): the pinned Gio exposes exactly the
bridge points needed - app.JavaVM() (the JavaVM) and app.AppContext()
(the Application context as a JNI object), both used by the new package.
Java classes under internal/androidjni/java (built by
android/scripts/build-java.sh with javac against
platforms/android-35/android.jar, packed as android-bridge.jar beside
the Go package - the pattern gogio expects, which picks the jar up and
packs it into classes.dex):

- WazzapService: the foreground service (manifest type dataSync), its
  own quiet ongoing notification, START_STICKY, started and stopped by
  the Go side. main() holds the process open after app.Main() returns
  for as long as the service runs (holdForService).
- Wazzap: static methods the Go side calls - startService, stopService,
  notify (a message notification per chat with a Reply RemoteInput and
  Mark as read actions, replaceable and cancelable), cancel,
  requestPermission (POST_NOTIFICATIONS, API 33+, from the Activity),
  requestIgnoreBatteryOptimizations.
- WazzapReceiver: the notifications' buttons broadcast to it; it calls
  the Go side's JNI exports (onReply/onMarkRead/onOpen) - all four
  exports (plus WazzapService's nativeStopped) resolved by
  System.loadLibrary("gio") since the app itself is libgio.so.

The Go side (all //go:build android): the JNI layer (thread attach, the
app's ClassLoader via the app context's getClassLoader - FindClass from
a native thread only sees the boot loader - and the Wazzap class's
method IDs), the high-level API (Start/Stop/Notify/Cancel/SetView/
RequestPermission/RequestIgnoreBatteryOptimizations/WaitForServiceStop,
events through SetHandler on the calling Java thread),
internal/notify/notify_android.go implementing the notify package on it
(slots into host.go's existing notify.Init path - no host changes), and
cmd/wazzap's startKeepAlive/holdForService. The window's View (an
Activity context) is handed to the bridge from ui/window_android.go's
windowHandle, which already sees AndroidViewEvent; the first view asks
for the notification permission. patch_manifest.py now also declares
the receiver and REQUEST_IGNORE_BATTERY_OPTIMIZATIONS.

gioui.org/x/notify was not used: it isn't pinned against this patched
Gio (v0.10.3 + patches/gio.patch) and the port's rule is to read, not
guess; own Java (pre-approved option) it is.

Bridge proof (compile level, the strongest without a device):
- classes.dex contains com/whatst3t/wazzap/{Wazzap,WazzapService,
  WazzapReceiver} (strings on the APK's classes.dex).
- libgio.so exports Java_com_whatst3t_wazzap_WazzapReceiver_onReply,
  _onMarkRead, _onOpen and Java_com_whatst3t_wazzap_WazzapService_
  nativeStopped (strings on the .so), matching the classes' native
  declarations.
- aapt on the patched APK: the receiver and service in the manifest,
  POST_NOTIFICATIONS, FOREGROUND_SERVICE, FOREGROUND_SERVICE_DATA_SYNC,
  REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, INTERNET; apksigner verify OK.

Artifacts (download/, SHA-256 in logs/apk-sha256-p6.txt):
- wazzap.apk 8d87435535830c3c1b84c77b7496b99641f1b420cda791bb945900834c22af3b
- wazzap-demo.apk 57dc92a75ee09ad6ed7742529f6b16d5c363f9b357148b17832ce5ac295115cd

Host regression: build, vet, gofmt, notices -check, full test suite 28
ok 0 FAIL, windows build all pass; android/arm64 build + go vet ./...
pass. (The suite and crossbuilds had to run staged and with -p=1: the
root-owned 3.3 GB snapshot in /tmp leaves too little for Go's workdirs
otherwise - every command and its real result is in the logs.)

All Android-runtime behaviour here is compiled, unverified on device.






## Phase 7: platform layers (completed 2026-12-18 UTC)

Java side (internal/androidjni/java/WazzapPlatform.java, in
android-bridge.jar): SAF file picking (ACTION_OPEN_DOCUMENT, filters
mapped to MIME types, picked documents copied into the cache dir, answers
through Wazzap.goResult), clipboard reads (ClipboardManager: text flag +
content-URI files; picture as PNG in the cache dir), open-link/open-file
intents (ACTION_VIEW; file MIME by extension), FLAG_SECURE
screen-capture blocking on the Activity's window, voice-note playback
(MediaPlayer, one at a time, volume/rate/seek before the play, end
reported as an event), and MediaRecorder voice capture (OGG Opus, API
29+; amplitude polling for the waveform; stop returns the length).

Go side:
- internal/androidjni: the platform class's method IDs, a goResult0 JNI
  export, and SubscribePlatform — the platform events (pick/clip/play/
  record) fan out to the packages that asked for them, so the bridge's
  own SetHandler (notify) and the platform subscribers coexist.
- internal/filepick: open blocks on a slot that the EventPick fills
  (DeliverPick); SAF's Activity result answers through the app's event
  loop. One pick at a time.
- internal/osclip: clipboard reads subscribe to EventClip; picture
  reads decode the PNG the Java side wrote. writeImage stays
  ErrUnsupported (needs a content provider of ours — documented).
- internal/ui/open_android.go: openURL/openTarget through ACTION_VIEW
  intents; open.go's desktop paths tagged !android. internal/wa:
  openFileOS split per OS; Android opens files with an intent.
- internal/desktop/capture_android.go: BlockCapture flags the Activity's
  window (FLAG_SECURE) — viewonce.go's blockCapture flows through it
  with the window's Android View as its handle.
- internal/video: an audio-only backend (MediaPlayer through the
  bridge): voice notes and sounds play; video files stay
  ErrUnsupported -> the UI opens them with the system's player (an
  ACTION_VIEW intent). Play ends land as EventPlay through
  SubscribePlatform. Seek mid-sound and SetRate mid-play are v1
  limitations (documented).
- internal/record: MediaRecorder capture. The Session records into an
  OGG file the bridge's recorder writes (oggNative()); ffmpeg never
  runs on Android — Check no longer demands it there, Finish returns
  the recorder's file as the message. Loudness levels come from
  RecordAmplitude polling (50 ms). Below API 29 Check returns
  ErrUnsupported cleanly. openMic keeps the desktop shape (record.go
  branches on oggNative for Start/Resume/Finish, both paths tested on
  the host).
- cmd/wazzap: startKeepAlive also calls video.Init() (the platform
  event router) — the headless demo path keeps working (tested).

Host regression after the phase: go build ./... OK, go vet ./... OK,
gofmt clean, notices -check OK (Noto Naskh Arabic added to the bundled
list — the Arabic test font from Phase 4), GOOS=windows build OK,
android/arm64 full-module build OK + go vet ./cmd/wazzap/... OK,
affected-package tests (ui, record, video, wa, filepick, desktop) all
ok. The whole-module suite runs at the end of the phase battery.

All Android-runtime behaviour is compiled, unverified on device. The
safest points to watch on the device: SAF result codes (gioui's
Activity's onActivityResult isn't ours — Gio's os_android.go may not
forward it; if picks never answer, the SAF dialog needs a Java-side
Activity of its own), the clipboard's event loop round trip, and
MediaRecorder's OGG on a real API 29+ device.

## Arabic/RTL fix (completed 2026-12-18 UTC)

The Phase 4 vision check had found Arabic paragraphs left-anchored with
long RTL lines clipping at bubbles' left edges: the shaper anchors a
line by the Locale's direction (gtx.Locale.Direction, LTR by default),
and an Arabic paragraph shaped LTR anchors left. internal/ui/rtl.go
(textLocale/rtlDominant: first strong rune) now shapes a
right-to-left-dominant text with an RTL Locale at the app's four
shaping sites — internal/ui/label.go (every u.label: bubbles, chat list
rows), internal/ui/styledtext/styledtext.go (rich message text),
internal/ui/composertext.go and readmore.go keep the plain Locale (the
composer is an editor; its hint is drawn by label.go's path already).
Lines anchor right, no left-edge clipping.

Verified: cmd/screenshot -phone renders 11 PNGs at 360x800/412x915
light/dark incl. phone-360x800-arabic-dark.png, all non-blank; the
whole-module host build/vet/notices/windows and android/arm64
build+vet pass; internal/ui tests pass (30.7s). NOTE for device tests:
the headless renderer's llvmpipe now needs libEGL_mesa + GLES2 in the
hostdeps sysroot (added to the sysroot this session; hostdeps.sh
regenerating on a fresh sandbox must re-extract them — libegl-mesa0
and libgles2 debs).

## Phase 8: docs, APKs, test binaries (completed 2026-12-18 UTC)

- android/{README.md,TESTING_ON_DEVICE.md,KNOWN_LIMITATIONS.md} written
  (full build-from-scratch recipe, the owner's device checklist, every
  stub/disabled/unverified item).
- APKs rebuilt with the Phase 7 jar + RTL fix (gogio + Option A manifest
  patch + apksigner; badging: com.whatst3t.wazzap 0.1.0.1, minSdk 26,
  targetSdk 35, arm64-v8a, launchable GioActivity; signer CN=Whatst3t):
  wazzap.apk 37bffa7ebaaed4905f6597a52e83ec73b0ab1d315998a56a85f4439d5066f1be
  wazzap-demo.apk 374dc1e8c90241818a56c87faefebe13de16e37a39dcde1dab9d4944a5bb3658
- android-test-binaries rebuilt at HEAD (3c7789a): wa/model/command/
  auto/sqlstore .test, all NDK arm64, OK.
- Notices: Noto Naskh Arabic covered (check passes).

Definition of done: host build/vet/gofmt/notices/windows + full test
suite (28 ok / 0 FAIL, rebuilt-sandbox baseline), android/arm64
full-module build + vet ./cmd/wazzap/..., signed APKs verified with
aapt/apksigner, mobile UI screenshot-verified (11 PNGs incl. Arabic),
pairing login/service/notifications/file picking/voice notes at compile
level with honest statuses, all commits pushed to android-port.

Everything Android-runtime remains compiled, unverified on device.

## Launch-crash audit + crash diagnostics (2026-12-19 UTC)

The owner installed both APKs on a real device; both crash at open.
Audit of everything that runs before the first frame (code reading +
decompiling the built APK with aapt/dexdump/nm):

Verified in the APK: all 7 bridge classes + 9 Gio classes in
classes.dex; jar merged by gogio's extraJars (d8 --min-api 26);
libgio.so exports 39 JNI symbols incl. Java_org_gioui_Gio_runGoMain
and Java_com_whatst3t_wazzap_Wazzap_goResult0; manifest: minSdk 26,
targetSdk 35, INTERNET + the 4 patched permissions, service/receiver
declared with the right attributes, Theme.GioApp resolves, 16 KB-page
LOAD alignment, resources.arsc stored, icons present; normal APK has
no -demo, demo APK does.

Suspects (ranked): (1) a native crash before any Java handler existed
was INVISIBLE — the default UncaughtExceptionHandler only logs Java
throws, and a Go-runtime abort (SIGABRT) leaves no report without
adb; "immediate crash on open, both APKs" fits a native abort in
startup (record_android's init() calls into androidjni before the JVM
exists, which withEnv rejects cleanly, but SetCrashOutput was never
installed and any other early fatal would vanish). (2) d8's
--min-api 26 desugaring of our jar is fine (compiled -source 8). (3)
WazzapPlatform's methods are only resolved when first called — class
load is safe on API 26. (4) FGS start happens inside main (app is
foreground; dataSync type matches its permission).

Response: WazzapCrash.java (Java UncaughtExceptionHandler appending
every uncaught throw + boot timeline to <externalFilesDir>/crash.log),
internal/wadebug (runtime/debug.SetCrashOutput appending the Go
runtime's own crash reports to the same file, installed in init()),
boot stages logged with Log.i tag "WazzapBoot" at every startup step
(main entered → flags/data dir → account opened → UI starting), and
the next launch shows the last crash report as a startup notice
(ui.Options.StartupNotice). Still cannot be verified here: no device.
What I could NOT rule out without a device log: a Go panic/abort in
wa.Open (SQLite, certificates), GL/Vulkan surface init in
GioActivity's first frame, or anything past runGoMain — the crash log
now catches all of these.

Regression: host build/vet/gofmt/notices/windows OK, android arm64
full-module build OK, full test suite 28 ok / 0 FAIL.
