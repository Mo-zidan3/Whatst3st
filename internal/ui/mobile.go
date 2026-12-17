package ui

import (
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/unit"
)

// The phone layout of the Android port: below singlePaneMaxW the card
// shows one pane at a time, like WhatsApp's phone app. The rail still
// picks the page; the conversation (with its info panel, search or
// Message info) covers the list, and the system back button
// (key.NameBack, see update) or the rail's page button goes back.

// singlePaneMaxW is the window width in dp under which the app shows one
// pane at a time: the two-column layout needs rail (68) + list (at least
// 280) + conversation (at least 380) beside each other, so a narrower
// window is a phone.
const singlePaneMaxW unit.Dp = 700

// holdDur is how long a touch press is held before it opens the menu a
// right click does (pressArea, popup.go).
const holdDur = 500 * time.Millisecond

// touchHold is a touch press on its way to becoming a long-press: it
// fires when held holdDur without moving past ten dp, and from then
// until its release nothing underneath may click (pressArea draws its
// handler without PassOp then).
type touchHold struct {
	key      string
	pos      image.Point
	deadline time.Time
	fired    bool
}

// narrow reports whether the window is phone-width, under singlePaneMaxW
// in dp, and so shows one pane at a time and sizes widgets for touch.
func (u *UI) narrow(gtx C) bool {
	if u.winWidth == 0 {
		return false // before the first frame
	}
	return float32(u.winWidth)/gtx.Metric.PxPerDp < float32(singlePaneMaxW)
}

// touchMode reports whether widgets should use touch target sizes.
func (u *UI) touchMode(gtx C) bool { return u.narrow(gtx) }

// menuRowH is a popup menu row's height: taller on touch, where a row
// must be a 48 dp target.
func (u *UI) menuRowH(gtx C) int {
	if u.touchMode(gtx) {
		return gtx.Dp(48)
	}
	return gtx.Dp(menuRowH)
}

// touchBtnSz is a round icon button's size (dp), for touch targets.
func (u *UI) touchBtnSz(gtx C, def unit.Dp) int {
	if u.touchMode(gtx) {
		return gtx.Dp(48)
	}
	return gtx.Dp(def)
}

// rightPaneOpen reports whether something occupies the conversation pane
// that should cover the list on a phone: an open conversation (with its
// info panel, search panel or Message info over it).
func (u *UI) rightPaneOpen() bool {
	return u.selected != nil && u.selPage == u.page &&
		u.page != pageStatus && u.page != pageSettings
}

// layoutMobilePane lays out only one of the two panes across sz: the
// conversation when one is open, else the list column. Unlike
// layoutSplit it can't be dragged apart.
func (u *UI) layoutMobilePane(gtx C, sz image.Point, list, right layout.Widget) D {
	if u.rightPaneOpen() {
		rgtx := gtx
		rgtx.Constraints = layout.Exact(sz)
		right(rgtx)
	} else {
		lgtx := gtx
		lgtx.Constraints = layout.Exact(sz)
		list(lgtx)
	}
	return D{Size: sz}
}
