//go:build android

package main

import (
	"strings"

	"github.com/chomosuke9/wazzapclients/internal/ui"
	wadebug "github.com/chomosuke9/wazzapclients/internal/wadebug"
)

// bootAndroid logs a startup stage (Log.i "WazzapBoot" through the
// Java side, the same line into crash.log).
func bootAndroid(stage string) { wadebug.Boot(stage) }

// lastCrashNotice is the last crash's report, worded for the toast the
// UI shows on the next launch, "" when none was logged.
func lastCrashNotice() string {
	crash := wadebug.LastCrash()
	if crash == "" {
		return ""
	}
	// The first lines carry the exception and its message; the whole
	// report stays in crash.log for the owner to pull.
	lines := strings.Split(strings.TrimSpace(crash), "\n")
	var b strings.Builder
	b.WriteString("The app crashed last time. The report is in crash.log")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "=== crash") && len(lines) > 1 {
		if second := strings.TrimSpace(lines[1]); second != "" {
			b.WriteString(": ")
			b.WriteString(second)
		}
	}
	b.WriteString(".")
	return b.String()
}

// clearLastCrash forgets the crash log once the app showed it.
func clearLastCrash() { wadebug.ClearCrash() }

// installCrashHandler sets the Java side's uncaught-exception handler
// (every Java crash lands in crash.log) and points the Go runtime's
// crash output at the same file.
func installCrashHandler() { wadebug.InstallCrashHandler() }

// setStartupNotice shows the notice once the UI's first frame is up.
func setStartupNotice(u *ui.UI) {
	if s := lastCrashNotice(); s != "" {
		u.SetStartupNotice(s)
	}
}
