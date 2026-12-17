//go:build !android

package main

import (
	"os"
	"path/filepath"
)

// defaultDataDir is where the desktop keeps its data: the OS's config
// directory (on Android, datadir_android.go uses app.DataDir instead).
func defaultDataDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "wazzap-data"
	}
	return filepath.Join(dir, "WazzapClients")
}
