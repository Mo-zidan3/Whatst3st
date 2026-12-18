# Known limitations of the Android port (v1)

Everything Android-runtime here is **compiled, unverified on device** (no
device in the sandbox). Items marked (device) need a phone test; the
rest is verified at compile/build level only.

## Disabled by design
- Voice/video calls: out of scope.
- /whisper and privacy-invading features: no Android UI, off by default.
- Self-update: inert (no -X main.version in the APK builds).
- Tray, start-at-login, drag-and-drop: desktop-only concepts (stubs).
- ffmpeg-dependent features — animated/sound stickers' video cards,
  transcription (whisper.cpp), status share-card videos: cleanly
  disabled ("not supported on Android"), never a crash.
- Sticker packs' sounds, voice transcription, translation: unchanged
  gating, unsupported on Android.

## Platform layer (Phase 7) — compiled, unverified on device (device)
- SAF file picking: ACTION_OPEN_DOCUMENT through the Activity; the
  answer rides Gio's event loop. **Risk: Gio's os_android.go may not
  forward onActivityResult to the Java side's hook; if picks never
  answer, WazzapPlatform needs its own Activity (v2).**
- Clipboard: reads (text flag + content-URI files, picture as PNG)
  round-trip through the event loop; file paste is rare on Android.
  writeImage stays ErrUnsupported (needs a content provider of ours).
- Voice notes: MediaRecorder OGG/Opus, **API 29+ only** (feature-gated;
  below API 29 recording is cleanly unsupported). Amplitude-based
  waveform. Unverified on device.
- Audio playback: MediaPlayer (one at a time). Mid-sound Seek and
  mid-play SetRate are v1 limitations; duration/position reporting is
  minimal (no seek bar granularity).
- Video playback: no in-app decoder — videos open with ACTION_VIEW
  (the system's player). Documented limitation.
- FLAG_SECURE capture blocking, open-link/open-file intents: compiled,
  unverified on device.

## UI (Phase 4)
- Single-pane under 700 dp; the rail (left page navigation) stays.
- Long-press (500 ms, 10 dp slop) stands in for right-click menus.
- IME/Arabic input: the composer's editor is Gio's — on-device IME
  behaviour (candidate windows, backspace, cursor) is an owner-test
  risk. Arabic display anchors right since the RTL fix, but mixed
  bidi punctuation at run boundaries can still look imperfect.

## Backend (Phase 5-6)
- Pairing-code login: implemented; needs a real secondary number to
  test (no WhatsApp servers touched in development).
- Foreground service + notifications: JNI bridge compiled, exported
  symbols and manifest verified; runtime behaviour (Doze, OEM battery
  killers, notification reply) unverified on device.

## Other
- modernc.org/sqlite on bionic: compiles; no long-run soak yet.
- The whole APK (gogio + apktool + apksigner) is built and verified
  with aapt/apksigner only; no install/launch test (no device).
