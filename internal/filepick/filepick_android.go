//go:build android

package filepick

// open has no dialog yet: Android needs the Storage Access Framework
// (an ACTION_OPEN_DOCUMENT intent), which the foreground service work
// (Phase 7) wires up. Until then picking files is cleanly unsupported,
// never a crash.
func open(title string, multiple bool, filters []Filter) ([]string, error) {
	return nil, ErrUnsupported
}
