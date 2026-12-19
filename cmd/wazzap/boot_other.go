//go:build !android

package main

import "github.com/chomosuke9/wazzapclients/internal/ui"

// bootAndroid does nothing on the desktop: no boot logging is needed.
func bootAndroid(string) {}

// lastCrashNotice is empty on the desktop.
func lastCrashNotice() string { return "" }

// clearLastCrash does nothing on the desktop.
func clearLastCrash() {}

// installCrashHandler does nothing on the desktop.
func installCrashHandler() {}

// setStartupNotice does nothing on the desktop.
func setStartupNotice(*ui.UI) {}
