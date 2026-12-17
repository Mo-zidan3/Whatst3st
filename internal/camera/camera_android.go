//go:build android

package camera

// launch reports the camera cleanly unsupported: opening the system
// camera app for a result needs an ACTION_IMAGE_CAPTURE intent with a
// content URI (Phase 7 candidate, not in the port's platform layers).
func launch() ([]string, error) {
	return nil, ErrUnsupported
}
