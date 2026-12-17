package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/chomosuke9/wazzapclients/internal/mock"
	"github.com/chomosuke9/wazzapclients/internal/model"
)

// TestPairLogin checks the login screen's phone-number pairing form: it
// takes a number and shows the code the backend returns (a phone can't
// scan its own screen; the steps to type the code in come with it).
func TestPairLogin(t *testing.T) {
	u := New(mock.New())
	u.conn = model.ConnEvent{State: model.StateQR, QR: "2@abc,def"}
	u.Start(func() {})
	var ops op.Ops
	r := &input.Router{}
	now := testNow()
	frame := func() {
		ops.Reset()
		u.Layout(layout.Context{Ops: &ops, Now: now, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(360, 800))})
		r.Frame(&ops)
		now = now.Add(10 * time.Millisecond)
	}
	frame()
	frame()
	if !u.narrow(frameCtx(u)) {
		t.Fatal("the test window is phone-sized")
	}
	if !u.pairSupported() {
		t.Fatal("the mock backend pairs with a phone number")
	}

	// The form takes a number, and asking for its code returns the demo's
	// (the mock's PairPhone answers at once, from a goroutine).
	u.login.pair.open = true
	u.login.pair.phone.SetText("+20 10 1234 5678")
	u.startPair()
	frame()
	deadline := time.Now().Add(5 * time.Second)
	for u.login.pair.busySnapshot() && time.Now().Before(deadline) {
		frame()
	}
	if _, done, code, errMsg := u.login.pair.snapshot(); !done || code == "" || errMsg != "" {
		t.Fatalf("no pairing code came: done=%v code=%q err=%q", done, code, errMsg)
	}
	if !u.login.pair.open {
		t.Fatal("the pair form left while showing its code")
	}
	// The form's frames, with the code showing, draw at phone size without
	// a panic (the QR code card laid out in one column).
	for range 3 {
		frame()
	}
}

// frameCtx is a context the size of the window, for asking the UI about.
func frameCtx(u *UI) C {
	var ops op.Ops
	return layout.Context{Ops: &ops, Now: testNow(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(360, 800))}
}
