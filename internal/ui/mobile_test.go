package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/chomosuke9/wazzapclients/internal/mock"
)

// mobileUI is a UI on a frame harness like the window's, at a phone or a
// desktop size.
func mobileUI(t *testing.T, w, h int) (u *UI, r *input.Router, frame func()) {
	t.Helper()
	u = New(mock.New())
	u.Start(func() {})
	var ops op.Ops
	r = &input.Router{}
	now := testNow()
	frame = func() {
		ops.Reset()
		u.Layout(layout.Context{Ops: &ops, Now: now, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(w, h))})
		r.Frame(&ops)
		now = now.Add(10 * time.Millisecond)
	}
	frame()
	return u, r, frame
}

// TestSinglePane checks the phone layout: under singlePaneMaxW the card
// shows one pane at a time, a conversation covering the chat list, and
// the system back button (key.NameBack, Android's) returning to the
// list. A desktop-wide window keeps the two-column layout.
func TestSinglePane(t *testing.T) {
	u, r, frame := mobileUI(t, 360, 800)
	if !u.narrow(gtxOf(u, 360, 800)) {
		t.Fatal("a 360 dp window is narrow")
	}
	if u.rightPaneOpen() {
		t.Fatal("no chat is open")
	}
	// Tap a chat row.
	p := f32.Pt(200, 400)
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Touch, Position: p},
		pointer.Event{Kind: pointer.Press, Source: pointer.Touch, Position: p, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Source: pointer.Touch, Position: p, Buttons: pointer.ButtonPrimary})
	frame()
	frame()
	if u.selected == nil {
		t.Fatal("tapping a chat didn't open it")
	}
	if !u.rightPaneOpen() {
		t.Fatal("the conversation should cover the list")
	}
	// The system back button returns to the list.
	r.Queue(key.Event{Name: key.NameBack, State: key.Press})
	frame()
	if u.selected != nil {
		t.Fatal("back didn't close the conversation")
	}

	// A desktop-wide window is not narrow.
	u2, _, _ := mobileUI(t, 1100, 700)
	if u2.narrow(gtxOf(u2, 1100, 700)) {
		t.Fatal("a 1100 dp window isn't narrow")
	}
}

// TestLongPress checks that a touch held half a second opens the menu a
// right click does, and that letting it go afterwards clicks nothing:
// the chat a long-press was started on stays closed.
func TestLongPress(t *testing.T) {
	u, r, frame := mobileUI(t, 360, 800)
	if u.selected != nil {
		t.Fatal("nothing starts open")
	}
	// Touch a chat row and hold it there.
	p := f32.Pt(200, 400)
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Touch, Position: p, Buttons: pointer.ButtonPrimary})
	frame()
	if u.hold.key == "" || u.hold.fired {
		t.Fatal("the touch press didn't arm a long-press")
	}
	// Held long enough, it fires and opens the row's menu.
	for range 60 { // 600 ms
		frame()
	}
	if !u.hold.fired {
		t.Fatal("the long-press never fired")
	}
	if !u.ctx.isOpen() {
		t.Fatal("the long-press didn't open a menu")
	}
	if u.selected != nil {
		t.Fatal("the long-press opened the chat too")
	}
	// Letting it go must not click the row, nor close the menu (the
	// shield takes the release alone).
	r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Touch, Position: p, Buttons: pointer.ButtonPrimary})
	frame()
	frame()
	if u.hold.fired {
		t.Fatal("the hold shield didn't let go with the touch")
	}
	if !u.ctx.isOpen() {
		t.Fatal("letting the touch go closed the menu")
	}
	if u.selected != nil {
		t.Fatal("letting the touch go clicked the row")
	}
}

// TestMobileInsets checks that layout with system-bar insets (Android
// 15's edge-to-edge) draws the content inside the safe area without a
// panic, at phone size and with a conversation open.
func TestMobileInsets(t *testing.T) {
	u, _, frame := mobileUI(t, 412, 915)
	u.insets = app.Insets{Top: unit.Dp(30), Bottom: unit.Dp(20), Left: unit.Dp(4), Right: unit.Dp(4)}
	u.SelectID("family")
	for range 5 {
		frame()
	}
	if u.selected == nil || !u.rightPaneOpen() {
		t.Fatal("the conversation didn't stay open under insets")
	}
}

// gtxOf is a context the size of the window, to ask the UI about.
func gtxOf(u *UI, w, h int) C {
	var ops op.Ops
	return layout.Context{Ops: &ops, Now: testNow(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(w, h))}
}
