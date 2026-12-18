//go:build !android

package record

// oggNative reports that encoding the recording needs the system's
// ffmpeg: the capture wrote a WAV.
func oggNative() bool { return false }
