package server

import (
	"net"
	"net/http"
)

// Keyboard shows this computer's on-screen keyboard, without being waited for.
type Keyboard interface{ Show() }

// WithKeyboard lets a gamepad on this computer bring up its keyboard. Without
// one, as in most tests, none is shown.
func WithKeyboard(keyboard Keyboard) Option {
	return func(s *server) { s.keyboard = keyboard }
}

// loopbackHost reports whether the page asking was opened as this computer.
func loopbackHost(header string) bool {
	host, ok := hostOnly(header)
	ip := net.ParseIP(host)
	return ok && (host == "localhost" || (ip != nil && ip.IsLoopback()))
}

// touchKeyboard needs no session, as the login screen has text fields too. Only
// this computer may ask, so that no phone or peer brings a keyboard up here. The
// Host header also keeps out a tunnel or a rebound name, which connect from
// loopback, and the content type another site's page.
func (s *server) touchKeyboard(w http.ResponseWriter, r *http.Request) {
	if !isLoopback(r) || !loopbackHost(r.Host) {
		writeError(w, http.StatusForbidden, "only available on this computer")
		return
	}
	if !requireJSON(w, r) {
		return
	}
	if s.keyboard != nil {
		s.keyboard.Show()
	}
	w.WriteHeader(http.StatusNoContent)
}
