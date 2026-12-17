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
