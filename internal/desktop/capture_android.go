//go:build android

package desktop

import "github.com/chomosuke9/wazzapclients/internal/androidjni"

// BlockCapture keeps the window out of screenshots and screen recordings
// while on: the Activity's FLAG_SECURE, set through the Java bridge. hwnd
// is the window's Android View (ui.window_android's windowHandle hands
// it over), whose context is the Activity whose window is flagged.
func BlockCapture(hwnd uintptr, on bool) {
	if hwnd == 0 {
		return // no window yet: the caller retries on a later frame
	}
	androidjni.BlockCapture(hwnd, on)
}
