//go:build android

package record

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chomosuke9/wazzapclients/internal/androidjni"
)

// supported reports whether this device has a microphone capture: the
// MediaRecorder path, whose OGG Opus output needs API 29. Below it
// (Android 9 and older) recording is cleanly unsupported. It is not a
// constant on Android (the check runs at init), so Check reads it
// through supportedRecord() below.
func supportedRecord() bool { return androidjni.RecordSupported() }

// supported is what record.go's Check reads on Android.
var supported = true

// hideWindow does nothing: there is no window to hide a console of.
func hideWindow(*exec.Cmd) {}

func init() {
	supported = supportedRecord()
}

// openMic starts the MediaRecorder through the Java bridge. Its OGG
// Opus output is what WhatsApp voice messages are, so Finish needs no
// ffmpeg pass on Android: the recorded file is the message. The sink
// the Session's design calls with PCM never runs — the bridge's
// recorder writes its own file; the loudness levels the UI draws are
// sampled from the recorder's amplitude instead (see Session.levels
// filling in watch).
func openMic(rate int, sink func([]byte), fail func(error)) (source, error) {
	if !supported {
		return nil, ErrUnsupported
	}
	f, err := os.CreateTemp(tempDir(), "voice-*.ogg")
	if err != nil {
		return nil, err
	}
	path := f.Name()
	f.Close()
	if err := androidjni.StartRecord(path); err != nil {
		os.Remove(path)
		return nil, fmt.Errorf("%w: %v", ErrNoMic, err)
	}
	if s := recording(); s != nil {
		s.mu.Lock()
		if s.path == "" {
			s.path = path // the Session's file: the message's OGG
		}
		s.mu.Unlock()
	}
	src := &androidSrc{path: path, fail: fail}
	go src.watch()
	return src, nil
}

// recording returns the session recording now, or nil. record.go calls
// setRecording around openMic.
var (
	recMu      sync.Mutex
	recSession *Session
)

func setRecording(s *Session) {
	recMu.Lock()
	recSession = s
	recMu.Unlock()
}

func recording() *Session {
	recMu.Lock()
	defer recMu.Unlock()
	return recSession
}

// tempDir is the scratch dir the recordings live in.
func tempDir() string {
	dir := filepath.Join(os.TempDir(), "WazzapClients")
	os.MkdirAll(dir, 0o700)
	return dir
}

// androidSrc is a running MediaRecorder capture. It fills the Session's
// loudness levels from the recorder's amplitude until stop, and tells
// the Session its file through its name (path) — the WAV the desktop
// paths record is this backend's OGG.
type androidSrc struct {
	path    string
	fail    func(error)
	stopped chan struct{}
}

// watch samples the recorder's amplitude into the Session's levels,
// one every 50 ms, until the capture stops. The Session's write path
// (sink) never runs on Android, so the levels come from here.
func (a *androidSrc) watch() {
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-a.stopped:
			return
		case <-tick.C:
			micLevel(androidjni.RecordAmplitude())
		}
	}
}

// micLevel adds one loudness level to the session recording now.
func micLevel(amp int) {
	s := recording()
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.levels) < WaveformLen {
		s.levels = append(s.levels, byte(min(100, amp/327)))
	}
}

// stop stops the recorder: the file is the message's OGG.
func (a *androidSrc) stop() {
	close(a.stopped)
	if _, err := androidjni.StopRecord(); err != nil && !strings.Contains(err.Error(), "too short") {
		a.fail(err)
	}
	setRecording(nil)
}
