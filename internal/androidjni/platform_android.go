//go:build android

package androidjni

/*
#cgo LDFLAGS: -landroid
#include "bridge.h"
*/
import "C"

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"gioui.org/app"
)

// Platform events (WazzapPlatform's answers), handed to the handler set
// with SetPlatformHandler.
const (
	// EventPick is a finished SAF file pick: Text the picked files'
	// paths, semicolon-separated, or "cancel".
	EventPick Kind = iota + 100
	// EventClip is a finished clipboard read: Text "1;files" when the
	// clipboard holds text, else "0;files", or "0" alone.
	EventClip
	// EventPlay is a played sound's end or failure: "end", "error n/m"
	// or the failure's name.
	EventPlay
	// EventRecord is a finished voice recording: "ok:length_ms" or
	// "stopped:length_ms".
	EventRecord
)

// Platform subscribers, by event kind: the packages that asked for
// each kind of answer (filepick the picks, osclip the clips, video the
// plays, record the recordings) register here, so several can coexist —
// SetHandler (the bridge's own events) stays separate.
var platformMu sync.Mutex
var platformSubs = map[Kind][]func(Event){}

// SubscribePlatform registers f for the events of kind. It runs on the
// Java thread that raised the event: hand the event over to the asking
// package's own goroutine.
func SubscribePlatform(kind Kind, f func(Event)) {
	platformMu.Lock()
	platformSubs[kind] = append(platformSubs[kind], f)
	platformMu.Unlock()
}

// SetPlatformHandler hands every platform event to f (the app's own
// catch-all, cmd/wazzap's router) after the subscribers.
func SetPlatformHandler(f func(Event)) {
	platformMu.Lock()
	platformAll = f
	platformMu.Unlock()
}

var platformAll func(Event)

func emitPlatform(e Event) {
	platformMu.Lock()
	subs := append([]func(Event){}, platformSubs[e.Kind]...)
	all := platformAll
	platformMu.Unlock()
	for _, f := range subs {
		f(e)
	}
	if all != nil {
		all(e)
	}
}

// PickFiles opens the system's file picker (Storage Access Framework).
// view is the window's Android View, whose context is the Activity that
// gets the pick's answer; title names the dialog; multiple allows more
// than one file; filters is the filter list flattened as "Name:ext,ext"
// strings. The answer comes back as an EventPick (the Activity result is
// asynchronous).
func PickFiles(view uintptr, title string, multiple bool, filters []string) error {
	if view == 0 {
		return errors.New("androidjni: no window yet")
	}
	return platform(func(env *C.JNIEnv) error {
		t := javaString(env, title)
		defer C.deleteLocalRef(env, C.jobject(t))
		arr := javaStringArray(env, filters)
		defer C.deleteLocalRef(env, C.jobject(arr))
		args := []jvalue{
			jvalue(view), // Activity
			jarg(C.jobject(t)),
			jvalue(b2j(multiple)),
			jarg(C.jobject(arr)),
		}
		C.callStaticVoidA(env, platformCls, mPick, varArgs(args))
		return javaErr(env)
	})
}

// ReadClip reads the system clipboard; the answer comes back as an
// EventClip (the clipboard service is asked there).
func ReadClip() error {
	return platform(func(env *C.JNIEnv) error {
		C.callStaticVoidA(env, platformCls, mClip, varArgs(nil))
		return javaErr(env)
	})
}

// ClipImage copies the clipboard's picture into the cache dir and
// returns its file, or "" when there is none.
func ClipImage() string {
	var out string
	err := platform(func(env *C.JNIEnv) error {
		r := C.callStaticObjectA(env, platformCls, sClipImage, varArgs(nil))
		if C.exceptionCheck(env) == 1 {
			C.exceptionClear(env)
			return nil
		}
		if r != noObject {
			out = goString(env, C.jstring(r))
			C.deleteLocalRef(env, C.jobject(r))
		}
		return nil
	})
	_ = err // a failed probe is an empty clipboard
	return out
}

// OpenLink opens a web link in the browser; the Go side has checked the
// scheme is http or https.
func OpenLink(url string) error { return ctxString(mOpenLink, url) }

// OpenFile opens a local file with the app that plays its type.
func OpenFile(path string) error { return ctxString(mOpenFile, path) }

// ctxString calls a static (Context, String)V method with the app context.
func ctxString(m C.jmethodID, arg string) error {
	return platform(func(env *C.JNIEnv) error {
		s := javaString(env, arg)
		defer C.deleteLocalRef(env, C.jobject(s))
		args := []jvalue{jvalue(app.AppContext()), jarg(C.jobject(s))}
		C.callStaticVoidA(env, platformCls, m, varArgs(args))
		return javaErr(env)
	})
}

// BlockCapture keeps the window out of screenshots and screen recordings
// while on: FLAG_SECURE on the Activity's window. view is the window's
// Android View.
func BlockCapture(view uintptr, on bool) error {
	if view == 0 {
		return errors.New("androidjni: no window yet")
	}
	return platform(func(env *C.JNIEnv) error {
		args := []jvalue{jvalue(view), jvalue(b2j(on))}
		C.callStaticVoidA(env, platformCls, mCapture, varArgs(args))
		return javaErr(env)
	})
}

// PlaySound plays a sound file: voice notes, audio files and sticker
// sounds, one at a time (the last is stopped). volume is 0 to 1, rate the
// playback speed (1 normal), seekSecs where to start. Its end or failure
// comes back as an EventPlay.
func PlaySound(path string, volume, rate, seekSecs float64) error {
	return platform(func(env *C.JNIEnv) error {
		s := javaString(env, path)
		defer C.deleteLocalRef(env, C.jobject(s))
		args := []jvalue{
			jarg(C.jobject(s)),
			jvalue(f2j(volume)),
			jvalue(f2j(rate)),
			jvalue(f2j(seekSecs)),
		}
		C.callStaticVoidA(env, platformCls, mPlay, varArgs(args))
		return javaErr(env)
	})
}

// SetPlayPaused pauses or resumes the one sound playing.
func SetPlayPaused(pause bool) error {
	return platform(func(env *C.JNIEnv) error {
		args := []jvalue{jvalue(b2j(pause))}
		C.callStaticVoidA(env, platformCls, mPause, varArgs(args))
		return javaErr(env)
	})
}

// StopPlay stops the one sound and frees it.
func StopPlay() error {
	return platform(func(env *C.JNIEnv) error {
		C.callStaticVoidA(env, platformCls, mStopPlay, varArgs(nil))
		return javaErr(env)
	})
}

// StartRecord starts a voice recording: MediaRecorder as OGG Opus, which
// needs API 29 (the Go side gates below it with RecordSupported). It
// returns an error when the recorder can't start.
func StartRecord(path string) error {
	var msg string
	err := platform(func(env *C.JNIEnv) error {
		s := javaString(env, path)
		defer C.deleteLocalRef(env, C.jobject(s))
		args := []jvalue{jarg(C.jobject(s))}
		r := C.callStaticObjectA(env, platformCls, mRecord, varArgs(args))
		if C.exceptionCheck(env) == 1 {
			C.exceptionClear(env)
			return errors.New("androidjni: startRecord threw")
		}
		if r != noObject {
			msg = goString(env, C.jstring(r))
			C.deleteLocalRef(env, C.jobject(r))
		}
		return nil
	})
	if err != nil {
		return err
	}
	if msg != "" {
		return errors.New("androidjni: MediaRecorder failed: " + msg)
	}
	return nil
}

// StopRecord stops the voice recording and returns its length in
// milliseconds; 0 with a nil error when nothing was recording, or an
// error when it was too short to save.
func StopRecord() (int, error) {
	var out string
	err := platform(func(env *C.JNIEnv) error {
		r := C.callStaticObjectA(env, platformCls, mStopRecord, varArgs(nil))
		if C.exceptionCheck(env) == 1 {
			C.exceptionClear(env)
			return nil
		}
		if r != noObject {
			out = goString(env, C.jstring(r))
			C.deleteLocalRef(env, C.jobject(r))
		}
		return nil
	})
	if err != nil || out == "" {
		return 0, err
	}
	kind, ms, ok := strings.Cut(out, ":")
	if !ok {
		return 0, errors.New("androidjni: stopRecord: " + out)
	}
	n, _ := strconv.Atoi(ms)
	if kind == "stopped" {
		return n, errors.New("the recording was too short")
	}
	return n, nil
}

// RecordAmplitude reads the recorder's current amplitude, 0 to 32767,
// for the loudness levels of the message's waveform.
func RecordAmplitude() int {
	var n int
	platform(func(env *C.JNIEnv) error {
		r := C.callStaticIntA(env, platformCls, sAmplitude, varArgs(nil))
		if C.exceptionCheck(env) == 1 {
			C.exceptionClear(env)
			return nil
		}
		n = int(r)
		return nil
	})
	return n
}

// RecordSupported reports whether this device can record voice notes:
// MediaRecorder's OGG output needs API 29.
func RecordSupported() bool {
	return platform(func(env *C.JNIEnv) error {
		args := []jvalue{}
		r := C.callStaticIntA(env, platformCls, sRecordOK, varArgs(args))
		if C.exceptionCheck(env) == 1 {
			C.exceptionClear(env)
			return errors.New("no")
		}
		if r != 1 {
			return errors.New("no")
		}
		return nil
	}) == nil
}

// Java_com_whatst3t_wazzap_Wazzap_goResult0 is the Java side's platform
// callback (Wazzap.goResult): WazzapPlatform's asynchronous answers.
//
//export Java_com_whatst3t_wazzap_Wazzap_goResult0
func Java_com_whatst3t_wazzap_Wazzap_goResult0(env *C.JNIEnv, cls C.jclass, event C.jint, seq C.jint, text C.jstring) {
	e := Event{Kind: Kind(event)}
	if text != noString {
		e.Text = goString(env, text)
	}
	switch e.Kind {
	case EventPick, EventClip, EventPlay, EventRecord:
		emitPlatform(e)
	}
}

var (
	platformOnce sync.Once
	platformErr  error

	// WazzapPlatform's method IDs (com.whatst3t.wazzap.WazzapPlatform).
	platformCls   C.jclass
	mPick         C.jmethodID // pickFiles(Activity, String, boolean, String[])V
	mClip         C.jmethodID // readClip()V
	sClipImage    C.jmethodID // clipImage()Ljava/lang/String;
	mOpenLink     C.jmethodID // openLink(Context, String)V
	mOpenFile     C.jmethodID // openFile(Context, String)V
	mCapture      C.jmethodID // blockCapture(View, boolean)V
	mPlay         C.jmethodID // play(String, float, float, float)V
	mPause        C.jmethodID // setPaused(boolean)V
	mStopPlay     C.jmethodID // stopPlay()V
	mRecord       C.jmethodID // startRecord(String)Ljava/lang/String;
	mStopRecord   C.jmethodID // stopRecord()Ljava/lang/String;
	sAmplitude    C.jmethodID // recordAmplitude()I
	sRecordOK     C.jmethodID // recordSupported()I
	sCrashLog     C.jmethodID // crashLogPath()Ljava/lang/String;
	mInstallCrash C.jmethodID // installCrashHandler()V
	mBoot         C.jmethodID // boot(String)V
	sLastCrash    C.jmethodID // lastCrash()Ljava/lang/String;
	mClearCrash   C.jmethodID // clearCrash()V
)

// initPlatform looks the WazzapPlatform class up (through the app's class
// loader, as the bridge does) and keeps its method IDs, handing the app
// context to the Java side first (WazzapPlatform's reads need it even
// before any of the bridge's own calls has set it).
func initPlatform(env *C.JNIEnv) error {
	if err := initBridge(env); err != nil {
		return err
	}
	ctx := C.jobject(app.AppContext())
	if ctx == noObject {
		return errors.New("androidjni: no app context")
	}
	if err := callSetContext(env, ctx); err != nil {
		return err
	}
	loader := classLoader(env)
	if loader == noObject {
		return errors.New("androidjni: no class loader")
	}
	name := mustString(env, "com.whatst3t.wazzap.WazzapPlatform")
	defer C.deleteLocalRef(env, C.jobject(name))
	cls := loadClass(env, loader, name)
	if cls == noClass {
		return errors.New("androidjni: the WazzapPlatform class didn't load")
	}
	platformCls = C.jclass(C.newGlobalRef(env, C.jobject(cls)))
	C.deleteLocalRef(env, C.jobject(cls))
	ids := []struct {
		id   *C.jmethodID
		name string
		sig  string
	}{
		{&mPick, "pickFiles", "(Landroid/app/Activity;Ljava/lang/String;Z[Ljava/lang/String;)V"},
		{&mClip, "readClip", "()V"},
		{&sClipImage, "clipImage", "()Ljava/lang/String;"},
		{&mOpenLink, "openLink", "(Landroid/content/Context;Ljava/lang/String;)V"},
		{&mOpenFile, "openFile", "(Landroid/content/Context;Ljava/lang/String;)V"},
		{&mCapture, "blockCapture", "(Landroid/view/View;Z)V"},
		{&mPlay, "play", "(Ljava/lang/String;FFF)V"},
		{&mPause, "setPaused", "(Z)V"},
		{&mStopPlay, "stopPlay", "()V"},
		{&mRecord, "startRecord", "(Ljava/lang/String;)Ljava/lang/String;"},
		{&mStopRecord, "stopRecord", "()Ljava/lang/String;"},
		{&sAmplitude, "recordAmplitude", "()I"},
		{&sRecordOK, "recordSupported", "()I"},
		{&sCrashLog, "crashLogPath", "()Ljava/lang/String;"},
		{&mInstallCrash, "installCrashHandler", "()V"},
		{&mBoot, "boot", "(Ljava/lang/String;)V"},
		{&sLastCrash, "lastCrash", "()Ljava/lang/String;"},
		{&mClearCrash, "clearCrash", "()V"},
	}
	for _, m := range ids {
		n := C.CString(m.name)
		s := C.CString(m.sig)
		*m.id = C.getStaticMethodID(env, platformCls, n, s)
		C.free(unsafe.Pointer(n))
		C.free(unsafe.Pointer(s))
	}
	for _, id := range []C.jmethodID{mPick, mClip, sClipImage, mOpenLink, mOpenFile, mCapture, mPlay, mPause, mStopPlay, mRecord, mStopRecord, sAmplitude, sRecordOK, sCrashLog, mInstallCrash, mBoot, sLastCrash, mClearCrash} {
		if id == nil {
			C.exceptionDescribe(env)
			C.exceptionClear(env)
			return errors.New("androidjni: a method of WazzapPlatform is missing")
		}
	}
	return nil
}

// callSetContext hands the app context to the Java side (Wazzap.setContext).
func callSetContext(env *C.JNIEnv, ctx C.jobject) error {
	n := C.CString("setContext")
	s := C.CString("(Landroid/content/Context;)V")
	defer C.free(unsafe.Pointer(n))
	defer C.free(unsafe.Pointer(s))
	m := C.getStaticMethodID(env, wazzapCls, n, s)
	if m == nil {
		C.exceptionClear(env)
		return errors.New("androidjni: no setContext")
	}
	C.callStaticVoidA(env, wazzapCls, m, varArgs([]jvalue{jvalue(ctx)}))
	return javaErr(env)
}

// platform initializes the platform class once, then runs f.
func platform(f func(env *C.JNIEnv) error) error {
	platformOnce.Do(func() {
		platformErr = withEnv(initPlatform)
	})
	if platformErr != nil {
		return platformErr
	}
	return withEnv(f)
}

// f2j is a Go float64 as a jfloat's bits in the jvalue union.
func f2j(f float64) jvalue { return jvalue(math.Float32bits(float32(f))) }

// CrashLogPath returns <externalFilesDir>/crash.log, "" when none.
func CrashLogPath() string { return platformCtxString(sCrashLog) }

// InstallCrashHandler sets the Java side's uncaught-exception handler
// (WazzapCrash): every Java crash lands in crash.log.
func InstallCrashHandler() error {
	return platform(func(env *C.JNIEnv) error {
		C.callStaticVoidA(env, platformCls, mInstallCrash, varArgs(nil))
		return javaErr(env)
	})
}

// Boot logs a startup stage: Log.i "WazzapBoot" and the same line in
// crash.log, the timeline a crash needs.
func Boot(stage string) error {
	return platform(func(env *C.JNIEnv) error {
		s := javaString(env, stage)
		defer C.deleteLocalRef(env, C.jobject(s))
		args := []jvalue{jarg(C.jobject(s))}
		C.callStaticVoidA(env, platformCls, mBoot, varArgs(args))
		return javaErr(env)
	})
}

// LastCrash returns the last crash's text (the Java side's log), "" when none.
func LastCrash() string { return platformCtxString(sLastCrash) }

// ClearCrash forgets the crash log once the app showed it.
func ClearCrash() error {
	return platform(func(env *C.JNIEnv) error {
		C.callStaticVoidA(env, platformCls, mClearCrash, varArgs(nil))
		return javaErr(env)
	})
}

// platformCtxString calls a static ()Ljava/lang/String; method.
func platformCtxString(m C.jmethodID) string {
	var out string
	platform(func(env *C.JNIEnv) error {
		r := C.callStaticObjectA(env, platformCls, m, varArgs(nil))
		if C.exceptionCheck(env) == 1 {
			C.exceptionClear(env)
			return nil
		}
		if r != noObject {
			out = goString(env, C.jstring(r))
			C.deleteLocalRef(env, C.jobject(r))
		}
		return nil
	})
	return out
}
