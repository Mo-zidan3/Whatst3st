package ui

import (
	"image"
	"strings"
	"sync"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/chomosuke9/wazzapclients/internal/model"
)

// Linking with a phone number, which phones need: a phone can't scan its
// own QR code, so WhatsApp takes an 8-character code instead (on the
// phone: Settings > Linked devices > Link a device > Link with phone
// number). The backend's part is model.PhonePairer; the QR code stays for
// desktops, and the login screen offers a link to switch between the two
// everywhere.

// pairSteps are the instructions shown once a code is on screen.
var pairSteps = []string{
	"Open WhatsApp on your phone",
	"Tap Settings, then Linked devices",
	"Tap Link a device, then Link with phone number",
	"Type in this code",
}

// pairState is the phone-number pairing form of the login screen. busy,
// code, err and done are written by the pairing goroutine and read by the
// UI's, so they sit under mu.
type pairState struct {
	open  bool          // the form shows instead of the QR code
	phone widget.Editor // the phone number, international format
	// seenBusy and seenDone are the last frame's snapshot, to redraw when
	// the goroutine's result lands.
	seenBusy, seenDone bool

	mu   sync.Mutex
	busy bool   // a PairPhone call is under way
	code string // "ABCD-EFGH", once it came
	err  string // why it didn't
	done bool   // a result is in (code or err)
}

func (p *pairState) set(code string, err error) {
	p.mu.Lock()
	p.busy, p.code, p.err, p.done = false, code, "", true
	if err != nil {
		p.err = err.Error()
	}
	p.mu.Unlock()
}

func (p *pairState) snapshot() (busy, done bool, code, errMsg string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.busy, p.done, p.code, p.err
}

// pairSupported reports whether the backend can pair by phone number.
func (u *UI) pairSupported() bool {
	_, ok := u.backend.(model.PhonePairer)
	return ok
}

// PreviewPair opens the login screen's phone-number form and asks the
// backend for a code, for previewing it (cmd/screenshot -phone): the demo
// backend answers at once. It does nothing once logged in.
func (u *UI) PreviewPair() {
	if u.conn.State.LoggedIn() {
		return
	}
	u.login.pair.open = true
	u.login.pair.phone.SetText("+20 100 123 4567")
	u.startPair()
}

// startPair asks the backend for the code of the number typed in. It
// blocks on the network, so it runs on a goroutine of its own.
func (u *UI) startPair() {
	p := &u.login.pair
	phone := strings.TrimSpace(p.phone.Text())
	if phone == "" {
		return
	}
	b, ok := u.backend.(model.PhonePairer)
	if !ok {
		p.mu.Lock()
		p.err = "this account can't be linked with a phone number"
		p.mu.Unlock()
		return
	}
	p.mu.Lock()
	p.busy, p.done, p.code, p.err = true, false, "", ""
	p.mu.Unlock()
	go func() {
		code, err := b.PairPhone(phone)
		p.set(code, err)
		if u.host != nil && u.host.win != nil {
			u.host.win.Invalidate()
		}
	}()
}

// updatePair reads the form's input events and the pairing result, on the
// UI goroutine.
func (u *UI) updatePair(gtx C) {
	p := &u.login.pair
	for {
		ev, ok := p.phone.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.SubmitEvent); ok {
			u.startPair()
		}
	}
	// A result that arrived from the goroutine redraws the form.
	if busy, done, _, _ := p.snapshot(); done != p.seenDone || busy != p.seenBusy {
		p.seenDone, p.seenBusy = done, busy
		gtx.Execute(op.InvalidateCmd{})
	}
	if u.btn("login:pairmode").Clicked(gtx) {
		p.open = !p.open
	}
	if !p.busySnapshot() && u.btn("login:pairsend").Clicked(gtx) {
		u.startPair()
	}
}

func (p *pairState) busySnapshot() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.busy
}

// layoutPairForm draws the phone-number form in the QR code's place: the
// number, the button that asks for the code, and the code itself once it
// comes, with the steps for typing it in on the phone.
func (u *UI) layoutPairForm(gtx C) D {
	p := u.pal
	pair := &u.login.pair
	sz := gtx.Dp(264)
	gtx.Constraints.Min = image.Point{}
	busy, done, code, errMsg := pair.snapshot()

	children := []layout.FlexChild{
		layout.Rigid(u.label(16, "Link with a phone number", p.Text, labelOpts{weight: font.SemiBold, maxLines: 1}).Layout),
		layout.Rigid(layout.Spacer{Height: 6}.Layout),
		layout.Rigid(func(gtx C) D {
			return u.label(14, "Your phone number, with its country code", p.TextSecondary, labelOpts{maxLines: 2}).Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: 14}.Layout),
		layout.Rigid(u.pairPhoneField),
	}
	if busy {
		children = append(children,
			layout.Rigid(layout.Spacer{Height: 16}.Layout),
			layout.Rigid(func(gtx C) D {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(48), gtx.Dp(48)))
				l := material.Loader(u.th)
				l.Color = p.Green
				return l.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Rigid(u.label(14, "Asking WhatsApp for the code\u2026", p.TextSecondary, labelOpts{maxLines: 1}).Layout),
		)
	} else if done && code != "" {
		children = append(children,
			layout.Rigid(layout.Spacer{Height: 18}.Layout),
			layout.Rigid(func(gtx C) D { return u.pairCode(gtx, code) }),
			layout.Rigid(layout.Spacer{Height: 18}.Layout),
		)
		for _, s := range pairSteps {
			children = append(children,
				layout.Rigid(u.label(14, s, p.TextSecondary, labelOpts{maxLines: 2}).Layout),
				layout.Rigid(layout.Spacer{Height: 6}.Layout),
			)
		}
	} else if errMsg != "" {
		children = append(children,
			layout.Rigid(layout.Spacer{Height: 12}.Layout),
			layout.Rigid(u.label(14, errMsg, rgb(0xea0038), labelOpts{maxLines: 3}).Layout),
		)
	}
	dims := layout.Inset{Left: 8, Right: 8}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, sz)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
	return D{Size: image.Pt(max(dims.Size.X, sz), dims.Size.Y)}
}

// pairPhoneField is the phone number's input and the button that sends it.
// A phone stacks the button under the field, where the two fit one line.
func (u *UI) pairPhoneField(gtx C) D {
	if u.narrow(gtx) {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D { return u.pairPhoneEditor(gtx) }),
			layout.Rigid(layout.Spacer{Height: 10}.Layout),
			layout.Rigid(func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return u.pairSendButton(gtx)
			}),
		)
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, u.pairPhoneEditor),
		layout.Rigid(layout.Spacer{Width: 10}.Layout),
		layout.Rigid(func(gtx C) D {
			return u.pairSendButton(gtx)
		}),
	)
}

// pairSendButton asks for the code; while one is being asked for, it sits
// inert.
func (u *UI) pairSendButton(gtx C) D {
	p := u.pal
	pair := &u.login.pair
	busy := pair.busySnapshot()
	label := "Get code"
	if busy {
		label = "\u2026"
	}
	return clickable(gtx, u.btn("login:pairsend"), func(gtx C) D {
		m := op.Record(gtx.Ops)
		d := layout.Inset{Top: 10, Bottom: 10, Left: 16, Right: 16}.Layout(gtx,
			u.label(15, label, p.OnGreen, labelOpts{weight: font.SemiBold, maxLines: 1}).Layout)
		call := m.Stop()
		fillRRect(gtx, image.Rectangle{Max: d.Size}, gtx.Dp(10), p.Green)
		call.Add(gtx.Ops)
		return d
	})
}

// pairCode is the code itself, big, like WhatsApp's.
func (u *UI) pairCode(gtx C, code string) D {
	p := u.pal
	return layout.Inset{}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Dp(230)
		m := op.Record(gtx.Ops)
		d := layout.Center.Layout(gtx, u.label(30, code, p.Text, labelOpts{weight: font.Bold, maxLines: 1}).Layout)
		call := m.Stop()
		fillRRect(gtx, image.Rectangle{Max: image.Pt(gtx.Constraints.Min.X, d.Size.Y+gtx.Dp(18))}, gtx.Dp(12), p.Panel)
		op.Offset(image.Pt(0, gtx.Dp(9))).Add(gtx.Ops)
		call.Add(gtx.Ops)
		return D{Size: image.Pt(gtx.Constraints.Min.X, d.Size.Y+gtx.Dp(18))}
	})
}

// layoutPairToggle is the link that switches the login card between the
// QR code and the phone-number form. A phone can't scan its own screen,
// so on a narrow one the form is what the card starts with.
func (u *UI) layoutPairToggle(gtx C) D {
	p := u.pal
	pair := &u.login.pair
	if !u.pairSupported() {
		return D{}
	}
	txt := "Link with phone number instead"
	if pair.open {
		txt = "Scan the QR code instead"
	}
	return clickable(gtx, u.btn("login:pairmode"), func(gtx C) D {
		return u.label(14, txt, p.Link, labelOpts{maxLines: 1}).Layout(gtx)
	})
}

// pairPhoneEditor is the phone number's input field.
func (u *UI) pairPhoneEditor(gtx C) D {
	p := u.pal
	pair := &u.login.pair
	pair.phone.SingleLine, pair.phone.Submit = true, true
	pair.phone.InputHint = key.HintTelephone
	m := op.Record(gtx.Ops)
	d := layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 8}.Layout(gtx, func(gtx C) D {
		e := material.Editor(u.th, &pair.phone, "+20 10 1234 5678")
		e.Color = p.Text
		e.HintColor = p.TextSecondary
		e.TextSize = 16
		return e.Layout(gtx)
	})
	call := m.Stop()
	fillRRect(gtx, image.Rectangle{Max: image.Pt(d.Size.X+gtx.Dp(2), d.Size.Y+gtx.Dp(2))}, gtx.Dp(10), p.PanelBorder)
	fillRRect(gtx, image.Rectangle{Max: image.Pt(d.Size.X, d.Size.Y)}, gtx.Dp(10), p.Panel)
	call.Add(gtx.Ops)
	return d
}
