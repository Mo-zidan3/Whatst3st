//go:build android

package record

// oggNative reports that the recorder itself writes the OGG Opus file
// WhatsApp sends (MediaRecorder), so no ffmpeg pass is needed.
func oggNative() bool { return true }
