//go:build android

package filepick

import (
	"strings"
	"sync"

	"github.com/chomosuke9/wazzapclients/internal/androidjni"
)

// open asks the system's file picker: the Storage Access Framework's
// ACTION_OPEN_DOCUMENT. Its answer is an Activity result, which the
// Java side hands back as a platform event that cmd/wazzap's handler
// routes to DeliverPick; open blocks on that, so Open keeps its
// everywhere-else contract (nil paths on cancel, an error when the
// dialog can't even be asked).
func open(title string, multiple bool, filters []Filter) ([]string, error) {
	slot := beginPick()
	if err := androidjni.PickFiles(androidjni.View(), title, multiple, flatten(filters)); err != nil {
		endPick(slot, nil, err)
		return nil, err
	}
	<-slot.done
	return slot.paths, slot.err
}

// flatten renders the filters as "Name:ext1,ext2" strings for the Java
// side's MIME mapping.
func flatten(filters []Filter) []string {
	out := make([]string, len(filters))
	for i, f := range filters {
		out[i] = f.Name + ":" + strings.Join(f.Exts, ",")
	}
	return out
}

// pickSlot is one pick under way. DeliverPick fills it from the Java
// thread that raised the event; open's goroutine reads it after done.
type pickSlot struct {
	done  chan struct{}
	paths []string
	err   error
}

var pickMu sync.Mutex
var pickCh *pickSlot // one pick at a time: a second SAF dialog would answer the first's

func init() {
	androidjni.SubscribePlatform(androidjni.EventPick, func(e androidjni.Event) {
		DeliverPick(e.Text)
	})
}

// DeliverPick hands one pick's answer (a platform EventPick: the paths
// semicolon-separated, or "cancel") to the goroutine waiting in open. It
// runs on the Java thread that raised it, called by cmd/wazzap's
// platform handler.
func DeliverPick(text string) {
	paths, err := splitPick(text)
	pickMu.Lock()
	if pickCh != nil {
		pickCh.paths, pickCh.err = paths, err
		close(pickCh.done)
		pickCh = nil
	}
	pickMu.Unlock()
}

func beginPick() *pickSlot {
	pickMu.Lock()
	defer pickMu.Unlock()
	if pickCh == nil {
		pickCh = &pickSlot{done: make(chan struct{})}
	}
	return pickCh
}

// endPick cancels a pick that never got an answer (its dialog couldn't
// even be asked).
func endPick(slot *pickSlot, paths []string, err error) {
	pickMu.Lock()
	defer pickMu.Unlock()
	if pickCh == slot {
		slot.paths, slot.err = paths, err
		close(slot.done)
		pickCh = nil
	}
}

func splitPick(text string) ([]string, error) {
	if text == "" || text == "cancel" {
		return nil, nil // the user closed the dialog
	}
	return strings.Split(text, ";"), nil
}
