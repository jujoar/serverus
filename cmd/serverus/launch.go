package main

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
)

// alreadyRunning reports whether this launch is a second one for the port. If it
// is, the running instance is shown in the browser. Otherwise release must be
// called on exit.
func alreadyRunning(host string, port int, browse func(string), out io.Writer) (running bool, release func()) {
	release, running, err := claimInstance("Serverus-" + strconv.Itoa(port))
	if err != nil {
		// Not worth refusing to start: a second instance still fails on the busy port.
		slog.Warn("single-instance check unavailable", "err", err)
		return false, func() {}
	}
	if !running {
		return false, release
	}
	url := displayURL(host, &net.TCPAddr{Port: port})
	fmt.Fprintf(out, "Serverus is already running at %s\n", url)
	if browse != nil {
		browse(url)
	}
	return true, func() {}
}
