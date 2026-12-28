package discovery

import (
	"net"
	"slices"
	"strconv"
)

// broadcastAddresses are the limited broadcast address and that of every
// network, since the former leaves through only one interface on Windows.
func broadcastAddresses(port int) []string {
	p := strconv.Itoa(port)
	list := []string{net.JoinHostPort("255.255.255.255", p)}
	interfaces, _ := net.Interfaces()
	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagBroadcast == 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok || ipnet.IP.To4() == nil || len(ipnet.Mask) != net.IPv4len {
				continue
			}
			ip := slices.Clone(ipnet.IP.To4())
			for k := range ip {
				ip[k] |= ^ipnet.Mask[k]
			}
			list = append(list, net.JoinHostPort(ip.String(), p))
		}
	}
	return list
}
