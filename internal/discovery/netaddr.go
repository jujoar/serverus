package discovery

import (
	"cmp"
	"net"
	"slices"
	"strings"
)

// Address is an IPv4 address of this machine that other devices can reach.
type Address struct {
	Interface net.Interface
	Net       *net.IPNet // the address and its subnet
	VPN       bool       // a VPN or Meshnet address; otherwise a LAN one
}

// cgnat is the range NordVPN Meshnet and Tailscale take their addresses from.
var cgnat = &net.IPNet{IP: net.IPv4(100, 64, 0, 0).To4(), Mask: net.CIDRMask(10, 32)}

// IsLAN reports whether ip is an RFC 1918 IPv4 address.
func IsLAN(ip net.IP) bool { return ip.To4() != nil && ip.IsPrivate() }

// IsVPN reports whether ip is in the CGNAT range (100.64.0.0/10).
func IsVPN(ip net.IP) bool { return cgnat.Contains(ip) }

// Adapters that may hold private addresses without being on the LAN: NordLynx
// has 10.5.0.2, and WSL or Docker take 172.x. An external Hyper-V switch is the
// real LAN, so not every "vEthernet" is listed.
var (
	virtualNames    = []string{"nordlynx", "tailscale", "wireguard", "vpn", "zerotier", "docker", "vmware", "virtualbox", "vethernet (wsl", "vethernet (default switch"}
	virtualPrefixes = []string{"tun", "tap", "wg", "utun", "br-", "virbr"}
)

func isVirtual(name string) bool {
	name = strings.ToLower(name)
	return slices.ContainsFunc(virtualNames, func(s string) bool { return strings.Contains(name, s) }) ||
		slices.ContainsFunc(virtualPrefixes, func(s string) bool { return strings.HasPrefix(name, s) })
}

// interfaceAddresses classifies the addresses of one interface.
func interfaceAddresses(ifi net.Interface, addrs []net.Addr) (list []Address) {
	if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagLoopback != 0 {
		return nil
	}
	var nets []*net.IPNet
	tunnel := ifi.Flags&net.FlagPointToPoint != 0 || isVirtual(ifi.Name)
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
			nets = append(nets, &net.IPNet{IP: n.IP.To4(), Mask: n.Mask})
			tunnel = tunnel || IsVPN(n.IP) // a Meshnet adapter, whatever its name
		}
	}
	for _, n := range nets {
		switch {
		case IsVPN(n.IP):
			list = append(list, Address{Interface: ifi, Net: n, VPN: true})
		case IsLAN(n.IP) && !tunnel && ifi.Flags&net.FlagMulticast != 0:
			list = append(list, Address{Interface: ifi, Net: n})
		}
	}
	return list
}

// LocalAddresses lists the addresses a server bound to bindHost is reachable
// at, home network ranges first.
func LocalAddresses(bindHost string) []Address {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var list []Address
	for _, ifi := range interfaces {
		if addrs, err := ifi.Addrs(); err == nil {
			list = append(list, interfaceAddresses(ifi, addrs)...)
		}
	}
	list = boundTo(bindHost, list)
	// 192.168 before 10 before 172: the likeliest home network first.
	rank := func(a Address) int { return slices.Index([]byte{192, 10, 172}, a.Net.IP[0]) }
	slices.SortStableFunc(list, func(a, b Address) int { return cmp.Compare(rank(a), rank(b)) })
	return list
}

// boundTo keeps what a listener on host accepts.
func boundTo(host string, list []Address) []Address {
	if host == "localhost" {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsUnspecified() {
		return list
	}
	return slices.DeleteFunc(list, func(a Address) bool { return !a.Net.IP.Equal(ip) })
}
