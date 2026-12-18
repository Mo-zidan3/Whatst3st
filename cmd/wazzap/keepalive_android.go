//go:build android

package main

import (
	"log"

	"github.com/chomosuke9/wazzapclients/internal/androidjni"
	"github.com/chomosuke9/wazzapclients/internal/video"
)

// startKeepAlive starts the foreground service that keeps the process,
// and with it the Go runtime and the WhatsApp connection, alive while
// the window is gone (Phase 6 of the Android port). The backend must be
// open first.
func startKeepAlive() {
	// The platform layer's event router (the sounds' ends) and the
	// service that keeps the process alive.
	video.Init()
	if err := androidjni.Start(); err != nil {
		log.Println("keeping the connection alive in the background failed:", err)
	}
}

// holdForService blocks after the window is gone for as long as the
// service runs; the process, and with it the service, would end with
// main returning.
func holdForService() {
	androidjni.WaitForServiceStop()
}
