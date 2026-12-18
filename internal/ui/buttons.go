package ui

import (
	"time"

	"gioui.org/layout"

	"github.com/chomosuke9/wazzapclients/internal/model"
)

// pressButton runs one of a message's buttons.
func (u *UI) pressButton(m *model.Message, i int) {
	// A double click on a button shouldn't answer twice.
	key := m.ID + ":" + itoa(i)
	if u.lastButton.key == key && u.now().Sub(u.lastButton.at) < time.Second {
		return
	}
	u.lastButton.key, u.lastButton.at = key, u.now()
	b := m.Buttons[i]
	switch b.Kind {
	case model.ButtonURL:
		if !openURL(b.Value) {
			u.toast("Couldn't open the link.")
		}
	case model.ButtonCopy:
		u.pendingCopy = b.Value
		u.toast("Code copied")
	case model.ButtonList:
		u.openListPick(m, i)
	default:
		if r := u.backend.PressButton(m, i, ""); r != nil {
			u.upsertMessage(r)
			u.scrollMessages(layout.Position{})
		}
	}
}
