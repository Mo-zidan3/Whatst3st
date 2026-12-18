//go:build !android

package main

// startKeepAlive does nothing where the OS keeps the process running
// without help (the desktop).
func startKeepAlive() {}

// holdForService does nothing: main returns when the window is gone.
func holdForService() {}
