package discovery

import (
	"bytes"
	"encoding/binary"
	"net"
	"slices"
	"testing"
)

func query(id uint16, class uint16, qtype uint16, names ...string) []byte {
	q := make([]byte, 12)
	binary.BigEndian.PutUint16(q, id)
	binary.BigEndian.PutUint16(q[4:], uint16(len(names)))
	for _, name := range names {
		q = binary.BigEndian.AppendUint16(appendName(q, name), qtype)
		q = binary.BigEndian.AppendUint16(q, class)
	}
	return q
}

func TestNameEncoding(t *testing.T) {
	msg := appendName(nil, "Serverus.local.")
	if want := []byte("\x08Serverus\x05local\x00"); !bytes.Equal(msg, want) {
		t.Fatalf("appendName = %q, want %q", msg, want)
	}
	msg = append(msg, 3, 'p', 'c', '1', 0xC0, 9) // pc1 + pointer to "local"
	for off, want := range map[int]string{0: "serverus.local.", 16: "pc1.local."} {
		name, next, err := readName(msg, off)
		if err != nil || name != want || next <= off {
			t.Errorf("readName(%d) = %q, %d, %v; want %q", off, name, next, err, want)
		}
	}
	for _, bad := range [][]byte{{0xC0, 0}, {5, 'a'}, {0xC0}, {}, {64, 0}} {
		if _, _, err := readName(bad, 0); err == nil {
			t.Errorf("readName(%v) accepted", bad)
		}
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Bowser Jr.": "bowser-jr", "  Peach's  PC ": "peachs-pc", "Salón_Niño": "salon-nino",
		"DESKTOP-1A2B": "desktop-1a2b", "!!!": "", "ルイージ": "",
	} {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
	if got := hostnames("Serverus"); !slices.Equal(got, []string{sharedName}) {
		t.Errorf("hostnames = %v", got)
	}
}

func TestMDNSReply(t *testing.T) {
	ip := net.ParseIP("192.168.1.85")
	names := hostnames("Bowser Jr")

	reply, unicast := mdnsReply(query(0, classIN, typeA, "SERVERUS.local."), mdnsPort, ip, names)
	want := append([]byte{0, 0, 0x84, 0, 0, 0, 0, 1, 0, 0, 0, 0}, appendName(nil, "serverus.local.")...)
	want = append(want, 0, 1, 0, 1, 0, 0, 0, 120, 0, 4, 192, 168, 1, 85)
	if unicast || !bytes.Equal(reply, want) {
		t.Fatalf("reply = %v (unicast %v), want %v", reply, unicast, want)
	}

	// The node's own name flushes caches, and a QU question gets a unicast reply.
	reply, unicast = mdnsReply(query(0, topBit|classIN, typeANY, "bowser-jr.local."), mdnsPort, ip, names)
	class := binary.BigEndian.Uint16(reply[12+len(appendName(nil, "bowser-jr.local."))+2:])
	if !unicast || class != topBit|classIN {
		t.Errorf("node name: unicast %v, class %#x", unicast, class)
	}

	// A legacy resolver gets its ID and question back.
	reply, unicast = mdnsReply(query(77, classIN, typeA, "serverus.local."), 50000, ip, names)
	if !unicast || binary.BigEndian.Uint16(reply) != 77 || binary.BigEndian.Uint16(reply[4:]) != 1 {
		t.Errorf("legacy reply = %v", reply)
	}

	response := query(0, classIN, typeA, "serverus.local.")
	response[2] = 0x84
	for name, q := range map[string][]byte{
		"other name": query(0, classIN, typeA, "printer.local."),
		"AAAA":       query(0, classIN, 28, "serverus.local."),
		"a response": response,
		"truncated":  query(0, classIN, typeA, "serverus.local.")[:20],
		"short":      {0, 1},
	} {
		if reply, _ := mdnsReply(q, mdnsPort, ip, names); reply != nil {
			t.Errorf("%s: answered %v", name, reply)
		}
	}
}

func TestInterfaceAddresses(t *testing.T) {
	up := net.FlagUp | net.FlagMulticast
	addrs := func(cidrs ...string) (list []net.Addr) {
		for _, c := range cidrs {
			ip, n, err := net.ParseCIDR(c)
			if err != nil {
				t.Fatal(err)
			}
			list = append(list, &net.IPNet{IP: ip, Mask: n.Mask})
		}
		return list
	}
	tests := []struct {
		name     string
		flags    net.Flags
		cidrs    []string
		lan, vpn int
	}{
		{"Wi-Fi", up, []string{"192.168.1.85/24", "fe80::1/64"}, 1, 0},
		{"Ethernet", up, []string{"10.0.0.4/8", "172.20.1.1/16"}, 2, 0},
		{"Ethernet", up, []string{"127.0.0.1/8", "169.254.3.4/16", "8.8.8.8/24"}, 0, 0},
		{"Ethernet", net.FlagMulticast, []string{"192.168.1.85/24"}, 0, 0}, // down
		{"NordLynx", up, []string{"10.5.0.2/16", "100.101.2.3/10"}, 0, 1},
		{"Ethernet 3", up, []string{"10.5.0.2/16", "100.64.0.9/10"}, 0, 1},
		{"vEthernet (WSL (Hyper-V firewall))", up, []string{"172.28.0.1/20"}, 0, 0},
		{"vEthernet (External)", up, []string{"192.168.1.85/24"}, 1, 0},
	}
	for _, tt := range tests {
		var lan, vpn int
		for _, a := range interfaceAddresses(net.Interface{Name: tt.name, Flags: tt.flags}, addrs(tt.cidrs...)) {
			if a.VPN {
				vpn++
			} else {
				lan++
			}
		}
		if lan != tt.lan || vpn != tt.vpn {
			t.Errorf("%s %v: lan %d vpn %d, want %d %d", tt.name, tt.cidrs, lan, vpn, tt.lan, tt.vpn)
		}
	}
}
