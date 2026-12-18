//go:build android

package androidjni

import "sync"

// Kind is what the Java side reported back.
type Kind int

const (
	// EventReply is the text sent from a notification's Reply box.
	EventReply Kind = iota
	// EventMarkRead is a notification's Mark as read button.
	EventMarkRead
	// EventOpen is a click on the notification itself.
	EventOpen
	// EventStopped says the foreground service ended.
	EventStopped
)

// Event is one activation of the Java side (a notification's buttons, or
// the service ending).
type Event struct {
	Kind Kind
	// ID is the chat the notification was for.
	ID string
	// Text is the reply, for EventReply.
	Text string
}

var (
	handlerMu sync.Mutex
	handler   func(Event)

	viewMu   sync.Mutex
	view     uintptr // the window's Android View, whose context is the Activity
	viewSeen bool

	stopMu      sync.Mutex
	stoppedOnce chan struct{}
)

// SetHandler sets the callback the Java side's events go to. It runs on
// the Java thread that raised the event: hand the event over to the UI's
// own goroutine.
func SetHandler(f func(Event)) {
	handlerMu.Lock()
	handler = f
	handlerMu.Unlock()
}

func emit(e Event) {
	handlerMu.Lock()
	f := handler
	handlerMu.Unlock()
	if f != nil {
		f(e)
	}
}

// Start starts the foreground service that keeps the process, and so the
// Go runtime and the WhatsApp connection, alive.
func Start() error { return callVoid(mStart) }

// Stop stops it; the process may end once it's gone (holdForService).
func Stop() error { return callVoid(mStop) }

// Notify shows a message notification: id its number (one per chat,
// replacing), chat the chat's ID (handed back with every activation),
// title and body what it says, silent without sound, reply with a Reply
// box and Mark as read buttons.
func Notify(id int, chat, title, body string, silent, reply bool) error {
	return notifyRaw(id, chat, title, body, silent, reply)
}

// Cancel takes a notification down: chat names it (logging), id is its
// number.
func Cancel(chat string, id int) error {
	return cancelRaw(id)
}

// SetView remembers the window's Android View, whose context is the
// Activity: the permission request needs it. The first time a view
// arrives, Android 13's notification permission is asked for.
func SetView(v uintptr) {
	viewMu.Lock()
	seen := viewSeen
	view, viewSeen = v, true
	viewMu.Unlock()
	if !seen {
		RequestPermission()
	}
}

// View returns the window's Android View, 0 before one arrived.
func View() uintptr {
	viewMu.Lock()
	defer viewMu.Unlock()
	return view
}

// RequestPermission asks for Android 13's POST_NOTIFICATIONS permission.
func RequestPermission() error {
	if err := bridge(); err != nil {
		return err
	}
	viewMu.Lock()
	v := view
	viewMu.Unlock()
	if v == 0 {
		return nil // no window yet; SetView asks when one comes
	}
	return permRaw(v)
}

// RequestIgnoreBatteryOptimizations asks the system to keep the app out
// of battery optimization, so its connection isn't dozed.
func RequestIgnoreBatteryOptimizations() error { return callVoid(mBattery) }

// WaitForServiceStop blocks until the service reports it ended (and
// returns at once if it never started).
func WaitForServiceStop() {
	stopMu.Lock()
	ch := stoppedOnce
	stopMu.Unlock()
	if ch != nil {
		<-ch
	}
}

// b2j is a Go bool as a jboolean value.
func b2j(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}
