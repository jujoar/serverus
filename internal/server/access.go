package server

import (
	"net"
	"net/http"
	"strconv"

	"serverus/internal/discovery"
)

// WithAccess tells the server the port it listens on, and whether port 80 leads
// to it, for the URLs it hands to other devices.
func WithAccess(port int, port80 bool) Option {
	return func(s *server) { s.port, s.port80 = port, port80 }
}

type accessInfo struct {
	MDNSURL      string   `json:"mdns_url"`                // "" without a LAN
	NodeMDNSURL  string   `json:"node_mdns_url,omitempty"` // this node only
	LANURLs      []string `json:"lan_urls"`
	VPNURLs      []string `json:"vpn_urls"`
	Port80Active bool     `json:"port80_active"`
	NodeName     string   `json:"node_name"`
}

// buildAccessURLs lists how other devices reach a node with these addresses.
// Names drop the port when port 80 leads here; IP addresses keep it.
func buildAccessURLs(port int, port80 bool, nodeName string, addrs []discovery.Address) accessInfo {
	url := func(host string, clean bool) string {
		if clean || port == 80 {
			return "http://" + host
		}
		return "http://" + net.JoinHostPort(host, strconv.Itoa(port))
	}
	info := accessInfo{LANURLs: []string{}, VPNURLs: []string{}, Port80Active: port80}
	for _, a := range addrs {
		if a.VPN {
			info.VPNURLs = append(info.VPNURLs, url(a.Net.IP.String(), false))
		} else {
			info.LANURLs = append(info.LANURLs, url(a.Net.IP.String(), false))
		}
	}
	if len(info.LANURLs) > 0 { // mDNS does not leave the LAN
		info.MDNSURL = url("serverus.local", port80)
		if slug := discovery.Slugify(nodeName); slug != "" && slug != "serverus" {
			info.NodeMDNSURL = url(slug+".local", port80)
		}
	}
	return info
}

func (s *server) accessURLs(w http.ResponseWriter, _ *http.Request) {
	var host string
	port := s.port
	if s.cfg.Server != nil {
		host = s.cfg.Server.Host
		if port == 0 {
			port = s.cfg.Server.Port
		}
	}
	name := s.cfg.Live().NodeName
	info := buildAccessURLs(port, s.port80, name, discovery.LocalAddresses(host))
	info.NodeName = name
	writeJSON(w, http.StatusOK, info)
}
