//go:build android

package desktop

// systemDark reports no preference: Android's own light/dark mode isn't
// read yet (it needs the Activity's Configuration, Phase 4/5 wiring). The
// app falls back to its chosen theme until then.
func systemDark() (dark, ok bool) { return false, false }
