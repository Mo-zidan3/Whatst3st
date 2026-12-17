//go:build android

package main

import (
	"path/filepath"

	"gioui.org/app"
)

// defaultDataDir is the app's own data directory on Android: Gio reads it
// from the Activity's Context (app.DataDir, which panics only before main
// runs; flag defaults are built inside main). The account directories and
// the session databases live under it, exactly as os.UserConfigDir's
// WazzapClients does on the desktop.
func defaultDataDir() string {
	dir, err := app.DataDir()
	if err != nil {
		return "wazzap-data"
	}
	return filepath.Join(dir, "WazzapClients")
}
