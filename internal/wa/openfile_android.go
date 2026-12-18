//go:build android

package wa

import "github.com/chomosuke9/wazzapclients/internal/androidjni"

// openFileOS opens a file with the app that plays its type: an
// ACTION_VIEW intent through the Java bridge.
func openFileOS(path string) error {
	return androidjni.OpenFile(path)
}
