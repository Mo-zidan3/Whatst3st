//go:build android

package osclip

import (
	"image"
	"image/png"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/chomosuke9/wazzapclients/internal/androidjni"
)

// The system clipboard on Android is the ClipboardManager, reached
// through the Java bridge. Reading it is synchronous enough for the app's
// polling (the paste menu's state); text still goes through Gio's own
// clipboard, as everywhere else. Files come from a content URI the
// clipboard's clip carries (rare on Android: few apps put files on the
// clipboard; pasting into the composer usually pastes a picture
// instead), and a picture read comes as a PNG in the cache dir.

var clipMu sync.Mutex
var clipFiles []string
var clipHasText bool
var clipRead bool // the last readClip's answer landed

// DeliverClip hands one clipboard read's answer (a platform EventClip:
// "1;file1;file2" when the clipboard holds text, "0;file1" when not, "0"
// alone when there is neither) to the readers below. It runs on the
// Java thread that raised it, called by cmd/wazzap's platform handler.
func DeliverClip(text string) {
	flag, rest, _ := strings.Cut(text, ";")
	clipMu.Lock()
	clipHasText = flag == "1"
	clipFiles = splitNonEmpty(rest)
	clipRead = true
	clipMu.Unlock()
}

func splitNonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for _, f := range strings.Split(s, ";") {
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

func init() {
	androidjni.SubscribePlatform(androidjni.EventClip, func(e androidjni.Event) {
		DeliverClip(e.Text)
	})
}

// refresh asks the clipboard once and waits for its answer (the
// ClipboardManager read is posted to the main thread by the Java side,
// which reports through the platform handler).
func refresh() {
	clipMu.Lock()
	clipRead = false
	clipMu.Unlock()
	if err := androidjni.ReadClip(); err != nil {
		// A failed read is an empty clipboard, not an error to show.
		clipMu.Lock()
		clipFiles, clipHasText, clipRead = nil, false, true
		clipMu.Unlock()
		return
	}
	// The answer arrives as an event; wait for it (bounded: a clipboard
	// service that never answers must not hang the caller).
	waitClip()
}

func files() []string {
	refresh()
	clipMu.Lock()
	defer clipMu.Unlock()
	return clipFiles
}

func hasText() bool {
	refresh()
	clipMu.Lock()
	defer clipMu.Unlock()
	return clipHasText
}

func readImage() image.Image {
	p := androidjni.ClipImage()
	if p == "" {
		return nil
	}
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil
	}
	os.Remove(p)
	return img
}

func writeImage(_ uintptr, img image.Image) error {
	// The app's own copy-to-clipboard of a picture: there is no
	// ClipboardManager setter without a UI thread dance (a ClipData of a
	// content URI needs a provider of ours); Gio's clipboard carries
	// text only. Keep it unsupported rather than half-built.
	return ErrUnsupported
}

// waitClip waits for the clipboard's answer. cmd/wazzap's platform
// handler calls DeliverClip on its event loop; the UI goroutine that
// asked (pasteFiles runs off the UI goroutine, as the desktop app's
// wl-paste path does) is woken by it.
func waitClip() {
	for i := 0; i < 200; i++ { // up to ~10 s
		clipMu.Lock()
		got := clipRead
		clipMu.Unlock()
		if got {
			return
		}
		sleep50ms()
	}
	clipMu.Lock()
	clipFiles, clipHasText, clipRead = nil, false, true
	clipMu.Unlock()
}

func sleep50ms() { time.Sleep(50 * time.Millisecond) }
