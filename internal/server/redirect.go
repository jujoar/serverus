package server

import (
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// StartRedirect tries to serve port 80 of host, redirecting to targetPort, so
// that URLs work without a port number. active reports whether they do; it is
// false if port 80 is taken or not permitted. stop releases the port.
func StartRedirect(host string, targetPort int) (active bool, stop func()) {
	if targetPort == 80 {
		return true, func() {}
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(host, "80"))
	if err != nil {
		slog.Info("port 80 unavailable, URLs need the port number", "err", err)
		return false, func() {}
	}
	srv := &http.Server{Handler: redirectHandler(targetPort), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, MaxHeaderBytes: 16 << 10,
		ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelDebug)}
	go func() { _ = srv.Serve(ln) }()
	return true, func() { _ = srv.Close() }
}

// redirectHandler sends every request to the same host and path on port.
func redirectHandler(port int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, ok := hostOnly(r.Host)
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid Host header")
			return
		}
		uri := r.URL.RequestURI()
		if !strings.HasPrefix(uri, "/") {
			uri = "/" // "OPTIONS *"
		}
		http.Redirect(w, r, "http://"+net.JoinHostPort(host, strconv.Itoa(port))+uri, http.StatusFound)
	}
}

// hostOnly strips the port of a Host header, accepting only a plain hostname or
// an IP address, so that the header cannot redirect elsewhere.
func hostOnly(header string) (string, bool) {
	host := header
	if h, port, err := net.SplitHostPort(header); err == nil {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return "", false
		}
		host = h
		if strings.HasPrefix(header, "[") {
			return host, net.ParseIP(host) != nil
		}
	} else if inner, ok := strings.CutPrefix(header, "["); ok {
		inner, ok = strings.CutSuffix(inner, "]")
		return inner, ok && net.ParseIP(inner) != nil
	}
	invalid := func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '.' && r != '-'
	}
	return host, host != "" && len(host) <= 253 && !strings.ContainsFunc(host, invalid)
}
