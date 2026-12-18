//go:build android

package ui

import (
	"gioui.org/app"
	"gioui.org/io/event"

	"github.com/chomosuke9/wazzapclients/internal/androidjni"
)

// windowHandle returns the Android view's handle, which tells a view
// event's window from another's (Gio sends AndroidViewEvent{}, View 0,
// when the view goes away): the host turns on what a new window needs
// when it changes. Dropped files don't exist on Android (see internal/
// desktop's stubs); the handle only distinguishes view changes.
func windowHandle(e event.Event) uintptr {
	switch e := e.(type) {
	case app.AndroidViewEvent:
		// The bridge's permission requests need the Activity, which the
		// view's context is (internal/androidjni).
		androidjni.SetView(e.View)
		return e.View
	}
	return 0
}
