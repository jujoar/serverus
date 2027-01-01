package main

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
)

// alreadyRunning reports whether this launch is a second one for the port. If it
// is, handOver asks the running instance to show itself; where that cannot be
// done, browse shows it from here. Otherwise release must be called on exit.
func alreadyRunning(host string, port int, browse func(string), handOver func(int) bool,
	out io.Writer) (running bool, release func()) {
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
	// A nil browse is -no-browser, which opens nothing anywhere.
	if browse != nil && (handOver == nil || !handOver(port)) {
		browse(url)
	}
	return true, func() {}
}
