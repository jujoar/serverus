package server

import (
	"net"
	"reflect"
	"testing"

	"serverus/internal/discovery"
)

func TestBuildAccessURLs(t *testing.T) {
	addr := func(ip string, vpn bool) discovery.Address {
		return discovery.Address{Net: &net.IPNet{IP: net.ParseIP(ip)}, VPN: vpn}
	}
	addrs := []discovery.Address{addr("192.168.1.85", false), addr("100.101.2.3", true)}

	got := buildAccessURLs(8080, false, "Bowser Jr", addrs)
	want := accessInfo{
		MDNSURL: "http://serverus.local:8080", NodeMDNSURL: "http://bowser-jr.local:8080",
		LANURLs: []string{"http://192.168.1.85:8080"}, VPNURLs: []string{"http://100.101.2.3:8080"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("without port 80: %+v, want %+v", got, want)
	}

	got = buildAccessURLs(8080, true, "", addrs)
	if got.MDNSURL != "http://serverus.local" || got.NodeMDNSURL != "" || got.LANURLs[0] != want.LANURLs[0] {
		t.Errorf("with port 80: %+v", got)
	}

	got = buildAccessURLs(80, true, "Serverus", addrs)
	if got.LANURLs[0] != "http://192.168.1.85" || got.NodeMDNSURL != "" {
		t.Errorf("on port 80: %+v", got)
	}

	got = buildAccessURLs(8080, true, "Bowser Jr", addrs[1:]) // VPN only
	if got.MDNSURL != "" || got.NodeMDNSURL != "" || len(got.LANURLs) != 0 || len(got.VPNURLs) != 1 {
		t.Errorf("VPN only: %+v", got)
	}
}

func TestAddressClassification(t *testing.T) {
	for ip, want := range map[string]struct{ lan, vpn bool }{
		"192.168.1.85": {lan: true}, "10.5.0.2": {lan: true}, "172.16.0.1": {lan: true}, "172.32.0.1": {},
		"100.64.0.1": {vpn: true}, "100.127.255.254": {vpn: true}, "100.128.0.1": {},
		"127.0.0.1": {}, "169.254.1.1": {}, "8.8.8.8": {}, "fd00::1": {},
	} {
		parsed := net.ParseIP(ip)
		if discovery.IsLAN(parsed) != want.lan || discovery.IsVPN(parsed) != want.vpn {
			t.Errorf("%s: lan %v vpn %v, want %+v", ip, discovery.IsLAN(parsed), discovery.IsVPN(parsed), want)
		}
	}
}
