// Package discovery finds Serverus nodes on the LAN with UDP broadcast beacons.
// Beacons are not authenticated: treat what they say only as a hint.
package discovery

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Defaults of a Service.
const (
	DefaultPort     = 41920
	DefaultInterval = 5 * time.Second
	DefaultTTL      = 30 * time.Second
	maxPacket       = 2048
	maxNodes        = 256
)

// Beacon is what a node tells the LAN. It must never carry a secret.
type Beacon struct {
	NodeID      string `json:"node_id"`
	NodeName    string `json:"node_name"`
	NetworkID   string `json:"network_id"`
	NetworkName string `json:"network_name"`
	HTTPPort    int    `json:"http_port"`
	SyncMode    string `json:"sync_mode"`
}

// Node is a discovered node. URL comes from the sender address of its beacon.
type Node struct {
	Beacon
	URL      string    `json:"url"`
	LastSeen time.Time `json:"last_seen"`
}

// Options configure a Service; zero values take the defaults.
type Options struct {
	Addr    string   // listen address; "": all interfaces on DefaultPort
	Targets []string // where to send; nil: the LAN broadcast addresses
	SelfID  string   // beacons of this node are ignored
	// Announce gives the beacon to send; false, or nil, only listens.
	Announce func() (Beacon, bool)
	OnNew    func(Node) // a node appeared or moved
	Interval time.Duration
	TTL      time.Duration
}

// Service sends and receives beacons.
type Service struct {
	opts Options
	conn *net.UDPConn

	mu    sync.Mutex
	nodes map[string]Node // by node ID
}

// Listen binds the UDP socket. Call Run to start.
func Listen(opts Options) (*Service, error) {
	opts.Addr = cmp.Or(opts.Addr, ":"+strconv.Itoa(DefaultPort))
	opts.Interval, opts.TTL = cmp.Or(opts.Interval, DefaultInterval), cmp.Or(opts.TTL, DefaultTTL)
	addr, err := net.ResolveUDPAddr("udp4", opts.Addr)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		return nil, err
	}
	return &Service{opts: opts, conn: conn, nodes: map[string]Node{}}, nil
}

// Addr is the bound address.
func (s *Service) Addr() string { return s.conn.LocalAddr().String() }

// Run announces and listens until ctx is canceled, then closes the socket.
func (s *Service) Run(ctx context.Context) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.receive()
	}()
	ticker := time.NewTicker(s.opts.Interval)
	defer ticker.Stop()
	for {
		s.announce()
		select {
		case <-ticker.C:
		case <-ctx.Done():
			s.conn.Close()
			<-done
			return
		}
	}
}

func (s *Service) announce() {
	if s.opts.Announce == nil {
		return
	}
	beacon, ok := s.opts.Announce()
	if !ok {
		return
	}
	data, err := json.Marshal(beacon)
	if err != nil {
		return
	}
	targets := s.opts.Targets
	if targets == nil {
		targets = broadcastAddresses(s.conn.LocalAddr().(*net.UDPAddr).Port)
	}
	for _, target := range targets {
		if addr, err := net.ResolveUDPAddr("udp4", target); err == nil {
			_, _ = s.conn.WriteToUDP(data, addr) // an interface may be down
		}
	}
}

func (s *Service) receive() {
	buf := make([]byte, maxPacket+1)
	for {
		n, from, err := s.conn.ReadFromUDP(buf)
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			time.Sleep(100 * time.Millisecond) // do not spin on a lasting error
			continue
		}
		var b Beacon
		if n > maxPacket || json.Unmarshal(buf[:n], &b) != nil || !s.valid(b) {
			continue
		}
		node := Node{Beacon: b, LastSeen: time.Now(),
			URL: "http://" + net.JoinHostPort(from.IP.String(), strconv.Itoa(b.HTTPPort))}
		if s.store(node) && s.opts.OnNew != nil {
			s.opts.OnNew(node)
		}
	}
}

// valid accepts only bounded, complete beacons of other nodes.
func (s *Service) valid(b Beacon) bool {
	long := slices.ContainsFunc([]string{b.NodeID, b.NodeName, b.NetworkID, b.NetworkName},
		func(v string) bool { return len(v) > 256 })
	return !long && b.NodeID != "" && b.NodeID != s.opts.SelfID && b.NetworkID != "" &&
		b.HTTPPort > 0 && b.HTTPPort <= 65535 && (b.SyncMode == "read_write" || b.SyncMode == "read_only")
}

// store reports whether the node is new or has a new address.
func (s *Service) store(node Node) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	old, known := s.nodes[node.NodeID]
	if !known && len(s.nodes) >= maxNodes {
		return false
	}
	s.nodes[node.NodeID] = node
	return !known || old.URL != node.URL || old.NetworkID != node.NetworkID
}

func (s *Service) expire() {
	for id, node := range s.nodes {
		if time.Since(node.LastSeen) > s.opts.TTL {
			delete(s.nodes, id)
		}
	}
}

// Nodes returns the nodes heard within the TTL, ordered by name.
func (s *Service) Nodes() []Node {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	list := make([]Node, 0, len(s.nodes))
	for _, node := range s.nodes {
		list = append(list, node)
	}
	slices.SortFunc(list, func(a, b Node) int {
		return cmp.Or(strings.Compare(a.NodeName, b.NodeName), strings.Compare(a.NodeID, b.NodeID))
	})
	return list
}
