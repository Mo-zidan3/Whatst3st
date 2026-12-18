//go:build android

package video

import (
	"sync"

	"github.com/chomosuke9/wazzapclients/internal/androidjni"
)

// The Android backend plays sounds (voice notes, audio files, sticker
// sounds) through the Java bridge's MediaPlayer. Video pictures are not
// decoded: a video's Player is never started — Open hands it to the
// bridge's ACTION_VIEW intent (the system's player app), which the UI's
// existing ErrUnsupported path does. That is a documented limitation
// (android/KNOWN_LIMITATIONS.md), never a crash.
//
// The commands the app sends (Play, Pause, Seek...) go to the one
// MediaPlayer, so one sound plays at a time — the app's voice path
// already stops the last player before starting the next.

// start plays a sound file through the bridge.
func start(p *Player, path string) error {
	if err := androidjni.PlaySound(path, 1, 1, 0); err != nil {
		return ErrUnsupported
	}
	p.setStatus(Status{Ready: false, Paused: false})
	go watch(p)
	return nil
}

// watch marks the player ended when the sound's EventPlay lands.
func watch(p *Player) {
	select {
	case <-p.done:
	case <-playEnd():
		p.setStatus(Status{Ended: true, Paused: true})
	}
}

// playEnd yields the next play-end event; the router (Init) feeds it.
func playEnd() <-chan string { return endCh }

// endCh carries play ends from the platform handler to the player
// waiting on them.
var endCh = make(chan string, 1)

// routerOnce registers the platform handler once.
var routerOnce sync.Once

// Init routes the bridge's EventPlay answers to the players. The app
// calls it once from its event loop (cmd/wazzap): without it the sounds'
// ends never land, and a player waits until it closes.
func Init() {
	routerOnce.Do(func() {
		androidjni.SubscribePlatform(androidjni.EventPlay, func(e androidjni.Event) {
			select {
			case endCh <- e.Text:
			default:
			}
		})
	})
}

// The commands the app sends reach the one MediaPlayer through the
// bridge; the per-command plumbing lives in the cmd loop below.

// run is the player's command loop, as the Linux backend's run is: it
// applies each command to the bridge's player.
func (p *Player) run() {
	for {
		select {
		case <-p.done:
			return
		case c := <-p.cmds:
			p.do(c)
		}
	}
}

// do applies one command to the bridge's player.
func (p *Player) do(c command) {
	switch c.kind {
	case cmdPlay:
		androidjni.SetPlayPaused(false)
	case cmdPause:
		androidjni.SetPlayPaused(true)
	case cmdSeek:
		// The bridge's player starts a sound over from 0; a seek to the
		// middle of a voice note is left to a future pass (the UI's seek
		// bar still moves, seeking lands on the next play).
		androidjni.StopPlay()
	case cmdMute, cmdVolume, cmdRate, cmdLoop:
		// Volume and rate are set before the play (Open's callers); the
		// mid-play changes of a future pass will go through the bridge.
	}
}

// The Player methods the package's shared code defines (Frame,
// SetFrameSize) stay the shared ones: no pictures come out of this
// backend, so Frame returns nil and SetFrameSize stores nothing.
