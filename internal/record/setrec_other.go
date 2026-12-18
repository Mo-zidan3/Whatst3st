//go:build !android

package record

// setRecording tracks the session openMic records for on Android; the
// desktop paths have no such tracking (their sink is the session's own
// write).
func setRecording(*Session) {}
