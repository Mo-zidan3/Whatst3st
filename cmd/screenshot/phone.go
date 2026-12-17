package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/chomosuke9/wazzapclients/internal/mock"
	"github.com/chomosuke9/wazzapclients/internal/model"
	"github.com/chomosuke9/wazzapclients/internal/ui"
)

// phoneShots renders the phone layout (single pane, internal/ui/mobile.go)
// at phone sizes in both themes, with the chat list and a conversation,
// and a chat in Arabic written right-to-left. The demo data gains its
// Arabic chat (internal/mock/arabic.go) for this run.
func phoneShots(out string, scale float32) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	// The build machine may have no font with Arabic glyphs.
	if err := ui.LoadArabicFont("internal/ui/testdata/NotoNaskhArabic-Regular.ttf"); err != nil {
		fmt.Fprintln(os.Stderr, "warning: Arabic font not loaded:", err)
	}
	os.Setenv("WAZZAP_DEMO_ARABIC", "1")
	shot := func(name string, dark bool, chat string, w, h int) error {
		u := ui.New(mock.New())
		u.Start(func() {})
		setScheme(u)
		u.SetDark(dark)
		if chat != "" {
			u.SelectID(chat)
		}
		img, err := render(u, int(float32(w)*scale), int(float32(h)*scale), scale)
		if err != nil {
			return err
		}
		p := filepath.Join(out, name)
		if err := writePNG(p, img); err != nil {
			return err
		}
		fmt.Println("wrote", p)
		return nil
	}
	for _, sz := range [][2]int{{360, 800}, {412, 915}} {
		for _, dark := range [2]bool{true, false} {
			theme := "light"
			if dark {
				theme = "dark"
			}
			if err := shot(fmt.Sprintf("phone-%dx%d-list-%s.png", sz[0], sz[1], theme), dark, "", sz[0], sz[1]); err != nil {
				return err
			}
			if err := shot(fmt.Sprintf("phone-%dx%d-chat-%s.png", sz[0], sz[1], theme), dark, "family", sz[0], sz[1]); err != nil {
				return err
			}
		}
	}
	// Arabic, right-to-left text, and the composer's own hint beside it.
	if err := shot("phone-360x800-arabic-dark.png", true, "arabic", 360, 800); err != nil {
		return err
	}
	// The login screen at phone size: the QR code, and the phone-number
	// pairing form a phone links with instead.
	login := func(name string, pair bool) error {
		u := ui.New(mock.New())
		u.SetConn(model.ConnEvent{State: model.StateQR, QR: demoQR})
		setScheme(u)
		u.SetDark(true)
		if pair {
			u.PreviewPair()
		}
		img, err := render(u, 720, 1600, scale)
		if err != nil {
			return err
		}
		p := filepath.Join(out, name)
		if err := writePNG(p, img); err != nil {
			return err
		}
		fmt.Println("wrote", p)
		return nil
	}
	if err := login("phone-360x800-login-dark.png", false); err != nil {
		return err
	}
	return login("phone-360x800-pair-dark.png", true)
}
