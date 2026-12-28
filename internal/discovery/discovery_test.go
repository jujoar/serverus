package discovery

import (
	"context"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

func start(t *testing.T, opts Options) *Service {
	t.Helper()
	opts.Addr = "127.0.0.1:0"
	if opts.Targets == nil {
		opts.Targets = []string{}
	}
	s, err := Listen(opts)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); s.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	return s
}

func beacon(id string) Beacon {
	return Beacon{NodeID: id, NodeName: id, NetworkID: "net", NetworkName: "Home",
		HTTPPort: 8080, SyncMode: "read_write"}
}

func wait(t *testing.T, found chan Node) Node {
	t.Helper()
	select {
	case n := <-found:
		return n
	case <-time.After(5 * time.Second):
		t.Fatal("no node discovered")
		return Node{}
	}
}

func TestDiscovery(t *testing.T) {
	found := make(chan Node, 4)
	listener := start(t, Options{SelfID: "me", TTL: time.Minute, OnNew: func(n Node) { found <- n }})

	send := func(data []byte) {
		conn, err := net.Dial("udp4", listener.Addr())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if _, err := conn.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	// Own, malformed and invalid beacons are ignored.
	own, _ := json.Marshal(beacon("me"))
	bad := beacon("bad")
	bad.HTTPPort = 70000
	invalid, _ := json.Marshal(bad)
	for _, data := range [][]byte{own, invalid, []byte("{"), []byte(strings.Repeat("x", maxPacket+10))} {
		send(data)
	}

	start(t, Options{SelfID: "peer", Targets: []string{listener.Addr()}, Interval: 10 * time.Millisecond,
		Announce: func() (Beacon, bool) { return beacon("peer"), true }})
	if n := wait(t, found); n.NodeID != "peer" || n.URL != "http://127.0.0.1:8080" {
		t.Fatalf("node = %+v", n)
	}
	if list := listener.Nodes(); len(list) != 1 || list[0].NodeID != "peer" {
		t.Fatalf("nodes = %+v", list)
	}
	if len(found) != 0 {
		t.Errorf("repeated beacons reported as new")
	}
}

func TestBeaconFieldsAndExpiry(t *testing.T) {
	data, _ := json.Marshal(beacon("a"))
	var fields map[string]any
	_ = json.Unmarshal(data, &fields)
	for _, name := range []string{"node_id", "node_name", "network_id", "network_name", "http_port", "sync_mode"} {
		delete(fields, name)
	}
	if len(fields) != 0 {
		t.Errorf("unexpected beacon fields: %v", fields)
	}

	s := &Service{opts: Options{TTL: time.Second}, nodes: map[string]Node{}}
	s.store(Node{Beacon: beacon("old"), LastSeen: time.Now().Add(-time.Minute)})
	s.store(Node{Beacon: beacon("new"), LastSeen: time.Now()})
	if list := s.Nodes(); len(list) != 1 || list[0].NodeID != "new" {
		t.Errorf("nodes = %+v", list)
	}
}
