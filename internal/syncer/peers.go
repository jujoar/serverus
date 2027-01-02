package syncer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
)

const (
	maxStateBytes = 64 << 20
	stateTimeout  = 30 * time.Second
	selfMessage   = "a node cannot peer with itself"
)

var (
	errSelf      = errors.New("address of this node")
	errUntrusted = errors.New("untrusted peer response")
)

// peers are the stored ones, then configured and discovered addresses not yet
// among them. A new address is stored only once it gives a signed answer.
func (s *Syncer) peers(ctx context.Context) ([]db.Peer, error) {
	stored, err := s.store.ListPeers(ctx)
	if err != nil {
		return nil, err
	}
	var list []db.Peer
	seen := map[string]bool{}
	for _, p := range stored {
		if p.NodeID != s.cfg.NodeID {
			list = append(list, p)
			seen[BaseURL(p.Address)] = true
		}
	}
	addresses := s.cfg.Live().Peers
	if s.discover != nil {
		addresses = append(addresses, s.discover()...)
	}
	for _, address := range addresses {
		if u := BaseURL(address); u != "" && !seen[u] {
			list = append(list, db.Peer{Address: u})
			seen[u] = true
		}
	}
	return list, nil
}

// BaseURL normalizes a peer address: "host:port" means plain HTTP.
func BaseURL(address string) string {
	address = strings.TrimRight(strings.TrimSpace(address), "/")
	if address != "" && !strings.Contains(address, "://") {
		address = "http://" + address
	}
	return address
}

// get sends a signed GET to a peer and returns the response and request nonce.
func (s *Syncer) get(ctx context.Context, p db.Peer, path string, query url.Values) (*http.Response, string, error) {
	return s.getWith(ctx, s.client, p, path, query)
}

func (s *Syncer) getWith(ctx context.Context, client *http.Client, p db.Peer, path string, query url.Values) (*http.Response, string, error) {
	key, err := mesh.DecodeKey(s.cfg.NetworkKey)
	if err != nil {
		return nil, "", err
	}
	target := BaseURL(p.Address) + path
	if query != nil {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, "", err
	}
	mesh.SignRequest(req, s.cfg.NetworkID, s.cfg.NodeID, key, nil, time.Now())
	resp, err := client.Do(req)
	return resp, req.Header.Get(mesh.HeaderNonce), err
}

// fetchState returns a peer's state only if this network's key signed it and
// encrypted it for this request.
func (s *Syncer) fetchState(ctx context.Context, p db.Peer) (State, error) {
	var state State
	ctx, cancel := context.WithTimeout(ctx, stateTimeout)
	defer cancel()
	nodeID, err := s.fetchSealed(ctx, s.client, p, "/api/mesh/state", nil, &state)
	if err != nil {
		return state, err
	}
	if nodeID == s.cfg.NodeID || state.NodeID != nodeID {
		return state, fmt.Errorf("%w: unexpected node ID", errUntrusted)
	}
	return state, nil
}

// fetchSealed reads into out what a peer signed and encrypted for this request,
// and returns the peer's node ID.
func (s *Syncer) fetchSealed(ctx context.Context, client *http.Client, p db.Peer, path string,
	query url.Values, out any) (string, error) {
	resp, nonce, err := s.getWith(ctx, client, p, path, query)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxStateBytes+1))
	switch {
	case err != nil:
		return "", err
	case resp.StatusCode == http.StatusBadRequest && strings.Contains(string(body), selfMessage):
		return "", errSelf
	case resp.StatusCode != http.StatusOK:
		return "", fmt.Errorf("%w: HTTP %d", errUntrusted, resp.StatusCode)
	case len(body) > maxStateBytes:
		return "", fmt.Errorf("%w: answer too large", errUntrusted)
	}
	key, err := mesh.DecodeKey(s.cfg.NetworkKey)
	if err != nil {
		return "", err
	}
	nodeID, err := mesh.VerifyResponse(resp.Header, resp.StatusCode, nonce, key, body)
	if err != nil {
		return "", fmt.Errorf("%w: %w", errUntrusted, err)
	}
	plain, err := mesh.DecryptPayload(key, body, mesh.StateAAD(s.cfg.NetworkID, nodeID, nonce))
	if err != nil {
		return "", fmt.Errorf("%w: %w", errUntrusted, err)
	}
	if err := json.Unmarshal(plain, out); err != nil {
		return "", fmt.Errorf("%w: %w", errUntrusted, err)
	}
	return nodeID, nil
}

func (s *Syncer) syncPeer(ctx context.Context, p db.Peer, full *bool) error {
	state, err := s.fetchState(ctx, p)
	if errors.Is(err, errSelf) {
		return nil
	}
	if err != nil {
		if p.NodeID != "" { // an address that never answered has no row to update
			p.Status, p.LastSeenAt, p.LastSyncAt = "offline", time.Time{}, time.Time{}
			if errors.Is(err, errUntrusted) {
				p.Status = "error"
			}
			err = errors.Join(err, s.store.UpsertPeer(ctx, p))
		}
		return err
	}
	if p.NodeID != "" && p.NodeID != state.NodeID { // the address has a new owner
		if err := s.store.DeletePeer(ctx, p.NodeID); err != nil {
			return err
		}
		p.LastSyncAt = time.Time{}
	}
	p.NodeID, p.Name, p.SyncMode = state.NodeID, state.NodeName, state.SyncMode
	p.LastSeenAt, p.Status = time.Now(), "online"

	if err := s.store.NotifyPeerJoined(ctx, state.NodeID, state.NodeName); err != nil {
		s.logger.Warn("peer notification failed", "err", err)
	}

	// A read-only peer is only a backup seed: it can supply songs that are
	// missing here and tell what was played on it, but its deletions and other
	// records are ignored.
	if state.SyncMode == config.SyncReadOnly {
		for i := range state.Songs {
			state.Songs[i].seed = true
		}
		err = s.downloadSongs(ctx, p, state.Songs, full)
		s.setPhase(PhaseMerging)
		err = errors.Join(err, s.store.MergeCluster(ctx, db.Cluster{Plays: ownPlays(state)}, nil))
	} else {
		err = s.applyDeletions(ctx, state)
		if err == nil {
			err = s.downloadSongs(ctx, p, state.Songs, full)
		}
		// Merged even if a download failed, and after them so plays find songs.
		s.setPhase(PhaseMerging)
		err = errors.Join(err, s.store.MergeCluster(ctx, state.Cluster, state.Tombstones))
	}
	// After the songs, so that videos find those just taken.
	err = errors.Join(err, s.syncMedia(ctx, p, state, full))
	if err != nil {
		p.Status = "error"
	} else {
		p.LastSyncAt = time.Now()
	}
	return errors.Join(err, s.store.UpsertPeer(ctx, p))
}

// ownPlays keeps the plays made on the peer itself.
func ownPlays(state State) (own []db.ClusterPlay) {
	for _, play := range state.Plays {
		if state.NodeID != "" && play.DeviceID == state.NodeID {
			own = append(own, play)
		}
	}
	return own
}
