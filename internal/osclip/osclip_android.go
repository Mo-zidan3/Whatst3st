//go:build android

package osclip

import "image"

// The system clipboard on Android is served through the platform
// (ClipboardManager) and is wired in Phase 7. Gio's own clipboard already
// carries text there; these file and picture paths stay cleanly
// unsupported until then.

func files() []string { return nil }

func hasText() bool { return false }

func readImage() image.Image { return nil }

func writeImage(_ uintptr, _ image.Image) error { return ErrUnsupported }
