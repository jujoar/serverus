package resolve

import (
	"net"
	"net/http"
	"net/netip"
	"slices"
	"syscall"
	"time"
)

// Ranges beyond what netip already calls private or local. The first one is that
// of carrier NAT, which VPNs such as NordVPN Meshnet use for their devices; the
// last ones can lead back to an IPv4 address.
var reserved = func() (prefixes []netip.Prefix) {
	for _, p := range []string{"100.64.0.0/10", "0.0.0.0/8", "192.0.0.0/24", "198.18.0.0/15", "240.0.0.0/4",
		"64:ff9b::/96", "64:ff9b:1::/48", "2001::/32", "2002::/16", "fec0::/10"} {
		prefixes = append(prefixes, netip.MustParsePrefix(p))
	}
	return prefixes
}()

// public reports whether ap is an address on the internet.
func public(ap netip.AddrPort) bool {
	addr := ap.Addr().Unmap().WithZone("")
	return addr.IsGlobalUnicast() && !addr.IsPrivate() &&
		!slices.ContainsFunc(reserved, func(p netip.Prefix) bool { return p.Contains(addr) })
}

// transport connects only where allow says. It checks the address that is about
// to be dialed, after name resolution, so a public name cannot point inward.
func transport(allow func(netip.AddrPort) bool) *http.Transport {
	dialer := &net.Dialer{Timeout: 15 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		if ap, err := netip.ParseAddrPort(address); err != nil || !allow(ap) {
			return ErrBlocked
		}
		return nil
	}}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil // a proxy would connect for us, unchecked
	t.DialContext = dialer.DialContext
	t.ResponseHeaderTimeout = 30 * time.Second
	return t
}
