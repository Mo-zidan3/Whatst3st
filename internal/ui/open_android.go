//go:build android

package ui

import (
	"net/url"

	"github.com/chomosuke9/wazzapclients/internal/androidjni"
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

// openTarget hands a URL to the system: an ACTION_VIEW intent, which
// the browser (or the app that owns the link's scheme) answers.
func openTarget(target string) bool {
	if err := androidjni.OpenLink(target); err != nil {
		return false
	}
	return true
}
