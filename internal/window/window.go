// Package window shows the Serverus web UI in a window of its own, through the
// Microsoft Edge WebView2 Runtime that Windows already has. It is written on the
// Win32 and COM APIs alone, without cgo or WebView2Loader.dll.
package window

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

// ErrNoRuntime means that the WebView2 Runtime is not installed, or that this
// system has no WebView2 at all.
var ErrNoRuntime = errors.New("the Microsoft Edge WebView2 Runtime is not installed")

// Options configure the window of one Serverus process.
type Options struct {
	DataDir  string           // WebView2's user data folder, which keeps the login
	External func(url string) // opens a link that leaves the app
}

// LocalURL is url with "localhost" spelled as the IPv4 loopback address, which
// the window opens without first trying ::1.
func LocalURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() != "localhost" {
		return raw
	}
	u.Host = "127.0.0.1"
	if port := portOf(raw); port != "" {
		u.Host = net.JoinHostPort(u.Host, port)
	}
	return u.String()
}

func portOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Port()
}

// sameOrigin reports whether two URLs share a scheme, host and port.
func sameOrigin(a, b string) bool {
	u, uerr := url.Parse(a)
	v, verr := url.Parse(b)
	return uerr == nil && verr == nil && u.Host != "" &&
		strings.EqualFold(u.Scheme, v.Scheme) && strings.EqualFold(u.Host, v.Host)
}

// isWeb reports whether link is one the default browser may be handed.
func isWeb(link string) bool {
	u, err := url.Parse(link)
	return err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}

// navigation is what the window does with a page load.
type navigation int

const (
	navStay     navigation = iota // load it here
	navExternal                   // give it to the default browser
	navBlock                      // drop it, such as a file dropped on the page
)

// route decides a navigation of the app served at app. The window has no address
// bar, so it never leaves the app.
func route(app, target string) navigation {
	scheme, _, _ := strings.Cut(target, ":")
	switch {
	case sameOrigin(app, target):
		return navStay
	case isWeb(target):
		return navExternal
	case scheme == "about" || scheme == "blob" || scheme == "data":
		return navStay
	}
	return navBlock
}

// The messages between the page and the window, as web/src/hooks/useFullscreen.ts
// spells them.
const (
	msgToggle = "fullscreen:toggle"
	msgQuery  = "fullscreen:query"
	msgOn     = "fullscreen:on"
	msgOff    = "fullscreen:off"
)

// pageScript runs before the page's own. It marks the window for the UI, and
// drops the browser's context menu except where it edits or copies text.
const pageScript = `window.__serverusShell = true
addEventListener('contextmenu', (e) => {
  if (!e.target.closest?.('input, textarea') && !String(getSelection())) e.preventDefault()
})`
