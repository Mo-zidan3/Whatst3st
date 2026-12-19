//go:build android

// Package wadebug is the Android port's crash diagnostics: Go runtime
// crashes (panics, fatal errors — including ones before main, since
// runtime/debug.SetCrashOutput is installed in an init()) append to the
// same crash.log the Java side's UncaughtExceptionHandler writes
// (WazzapCrash), next to each other for one crash: the Java stack above
// the native one. Boot stages log with Log.i "WazzapBoot" through the
// Java side too, so logcat and crash.log tell the same timeline.
package wadebug

import (
	"fmt"
	"os"
	"runtime/debug"
	"sync"
	"time"

	"github.com/chomosuke9/wazzapclients/internal/androidjni"
)

// logMu serializes the appends (the crash output is written by the
// runtime on a dying thread; the file is opened once and kept).
var (
	logMu sync.Mutex
	logF  *os.File
)

// Install points the Go runtime's crash output at the crash log: every
// panic and fatal error's report lands there, appended, never replacing
// the Java side's entries. Call it as early as possible; from an
// init() it covers crashes before main as well. It never fails the
// program: without a path, the runtime's stderr output stays.
func Install() {
	path := crashPath()
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	logMu.Lock()
	logF = f
	logMu.Unlock()
	// The separator keeps one crash's Java stack and Go report readable
	// side by side in the same file.
	fmt.Fprintf(f, "=== go runtime attached ===\n")
	debug.SetCrashOutput(f, debug.CrashOptions{})
}

// appendCrashLog writes one boot stage to the crash log (the same file
// Install opened; a late Install covers the earlier lines through the
// Java side's boot()).
func appendCrashLog(line string) {
	logMu.Lock()
	defer logMu.Unlock()
	if logF != nil {
		fmt.Fprintln(logF, line)
	}
}

// crashPath is the crash log's path: <external files dir>/crash.log,
// asked from the Java side (WazzapCrash.crashLogPath), which needs the
// app context. Before it is up (init() before runGoMain), the Java
// side has none either and the stage is only in logcat.
func crashPath() string { return androidjni.CrashLogPath() }

// Boot logs a startup stage: Log.i "WazzapBoot" through the Java side
// and the same line in crash.log. Best effort: before the bridge is up
// the stage goes to stderr only.
func Boot(stage string) {
	if err := androidjni.Boot(stage); err != nil {
		fmt.Fprintln(os.Stderr, "WazzapBoot", stage)
	}
}

// InstallCrashHandler sets the Java side's uncaught-exception handler
// (every Java crash lands in crash.log), for main to call once the
// bridge is up.
func InstallCrashHandler() {
	if err := androidjni.InstallCrashHandler(); err != nil {
		fmt.Fprintln(os.Stderr, "WazzapBoot: crash handler:", err)
	}
}

// LastCrash returns the last crash's text, "" when none: the app shows
// it on the next launch (cmd/wazzap).
func LastCrash() string { return androidjni.LastCrash() }

// ClearCrash forgets the crash log once the app showed it.
func ClearCrash() {
	if err := androidjni.ClearCrash(); err != nil {
		fmt.Fprintln(os.Stderr, "WazzapBoot: clear crash:", err)
	}
}

// stamp is the time a boot line carries.
func stamp() string { return time.Now().UTC().Format("2006-01-02 15:04:05.000") }

func init() {
	// As early as possible: a crash before main must still be caught.
	Install()
}
