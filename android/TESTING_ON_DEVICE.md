# Testing on a device (owner checklist)

Setup: install `download/wazzap-demo.apk` first (demo mode, no servers):
`adb install -r wazzap-demo.apk`. Then the real one, `wazzap.apk`, with
a **secondary phone number** you control.

1. **Demo pass**: install the demo APK, open it: chat list renders,
   open a chat, send a demo message, long-press a message (500 ms)
   -> the menu opens; system back -> chat closes to the list.
2. **Pairing-code login**: wazzap.apk, choose "Link with phone number
   instead", enter the secondary number, get the code, type it on the
   phone (WhatsApp > Linked devices). Watch for the QR/pair screen
   layout on narrow phones (360x800 class).
3. **Receive/send**: from the phone send a text, a photo, a voice note
   to the device; reply; verify media downloads, bubbles, Arabic text
   anchoring right (send Arabic text).
4. **Background 30 min**: press Home, leave 30 min (screen off part of
   it): the service's quiet notification stays, messages still
   arrive, notifications show with Reply and Mark-as-read (Reply sends
   the text from the shade).
5. **Battery prompt**: Settings > Connection: tap the battery
   optimization exemption; POST_NOTIFICATIONS asks on first view.
6. **Voice note**: record in a chat, pause/resume, send; play it back
   (API 29+). Below API 29 recording must say unsupported, not crash.
7. **File send**: attach -> SAF picker opens, pick a photo, it sends.
8. **Rotation**: rotate the device; layout must not restart or blank.
9. **Process kill**: `adb shell am kill com.whatst3t.wazzap` while
   backgrounded; restart and check the session persisted (data dir).
10. Screenshots with `adb shell screencap` of the app in each state.

If SAF picks never answer: see KNOWN_LIMITATIONS (Gio Activity result
forwarding) — the pick falls back to "cancel".
