//go:build android

package main

import (
	"fmt"
	"os"
)

// memprobe is a desktop (Windows and Linux) memory benchmark; on Android
// there is nothing for it to measure.
func main() {
	fmt.Fprintln(os.Stderr, "memprobe runs on Windows and Linux only")
	os.Exit(1)
}
