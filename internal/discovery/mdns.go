package discovery

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	mdnsPort       = 5353
	sharedName     = "serverus.local." // answered by every node
	rescanInterval = 30 * time.Second  // networks come and go
)

var mdnsGroup = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: mdnsPort}

var asciiFold = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n", "'", "", "’", "")

// Slugify turns a node name into a DNS label, or "" if nothing usable is left.
func Slugify(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range asciiFold.Replace(strings.ToLower(name)) {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			dash = b.Len() > 0
			continue
		}
		if dash {
			b.WriteByte('-')
			dash = false
		}
		b.WriteRune(r)
	}
	slug := b.String()
	return strings.TrimRight(slug[:min(len(slug), 63)], "-")
}

func hostnames(nodeName string) []string {
	names := []string{sharedName}
	if slug := Slugify(nodeName); slug != "" && slug+".local." != sharedName {
		names = append(names, slug+".local.")
	}
	return names
}

// RunMDNS answers for serverus.local and <node>.local on every LAN interface of
// a server bound to bindHost, until ctx is canceled. nodeName is read on every
// query, so a rename applies at once. It is best effort: failures are logged.
func RunMDNS(ctx context.Context, bindHost string, nodeName func() string) {
	conns := map[string]*net.UDPConn{} // by interface and subnet
	failed := map[string]bool{}
	var wg sync.WaitGroup
	defer func() {
		for _, conn := range conns {
			conn.Close()
		}
		wg.Wait()
	}()
	ticker := time.NewTicker(rescanInterval)
	defer ticker.Stop()
	for {
		want := map[string]Address{}
		for _, a := range LocalAddresses(bindHost) {
			if !a.VPN {
				want[a.Interface.Name+" "+a.Net.String()] = a
			}
		}
		for key, conn := range conns {
			if _, ok := want[key]; !ok {
				conn.Close()
				delete(conns, key)
			}
		}
		for key, a := range want {
			if conns[key] != nil {
				continue
			}
			conn, err := net.ListenMulticastUDP("udp4", &a.Interface, mdnsGroup)
			if err != nil {
				if !failed[key] {
					slog.Warn("mDNS unavailable", "interface", a.Interface.Name, "err", err)
					failed[key] = true
				}
				continue
			}
			conns[key] = conn
			wg.Go(func() { serveMDNS(conn, a.Net, nodeName) })
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}

// serveMDNS answers queries from the subnet of one interface until conn closes.
// Filtering on the subnet keeps each reply to the address its sender can reach.
func serveMDNS(conn *net.UDPConn, subnet *net.IPNet, nodeName func() string) {
	buf := make([]byte, 9000)
	for {
		n, from, err := conn.ReadFromUDP(buf)
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			time.Sleep(100 * time.Millisecond) // do not spin on a lasting error
			continue
		}
		if !subnet.Contains(from.IP) {
			continue
		}
		reply, unicast := mdnsReply(buf[:n], from.Port, subnet.IP, hostnames(nodeName()))
		if reply == nil {
			continue
		}
		to := mdnsGroup
		if unicast {
			to = from
		}
		_, _ = conn.WriteToUDP(reply, to)
	}
}
