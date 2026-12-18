//go:build !android

package ui

import (
	"net/url"
	"os/exec"
	"runtime"
)

// openURL opens a web link in the default browser. Only http and https
// links are opened.
func openURL(link string) bool {
	p, err := url.Parse(link)
	if err != nil || (p.Scheme != "http" && p.Scheme != "https") || p.Host == "" {
		return false
	}
	return openTarget(p.String())
}

// openTarget hands a URL to the system, which opens it with its app.
func openTarget(target string) bool {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	if cmd.Start() != nil {
		return false
	}
	go cmd.Wait() // reap the process
	return true
}
