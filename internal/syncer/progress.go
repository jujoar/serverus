package syncer

import (
	"time"

	"serverus/internal/db"
)

// Sync phases.
const (
	PhaseIdle        = "idle"
	PhaseScanning    = "scanning"
	PhaseConnecting  = "connecting"
	PhaseDeleting    = "deleting"
	PhaseDownloading = "downloading"
	PhaseMerging     = "merging"
	PhaseMedia       = "media" // custom visuals and song videos
)

// Progress describes the running cycle, or the last one.
type Progress struct {
	Running     bool   `json:"running"`
	Phase       string `json:"phase"`
	CurrentPeer string `json:"current_peer"`
	Processed   int    `json:"processed"` // songs downloaded or given up on
	Total       int    `json:"total"`     // songs to download, as known so far
	Percent     int    `json:"percent"`   // never decreases within a cycle
	// Visuals and song videos, counted apart from songs.
	MediaDone       int       `json:"media_done"`
	MediaTotal      int       `json:"media_total"`
	MediaBytes      int64     `json:"media_bytes"`
	MediaTotalBytes int64     `json:"media_total_bytes"`
	LastSyncAt      time.Time `json:"last_sync_at,omitzero"`
	LastError       string    `json:"last_error"`

	peer, peers, peerDone, peerTotal int
}

// Progress returns a snapshot; it is safe to call during a sync.
func (s *Syncer) Progress() Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.progress
}

func (s *Syncer) update(change func(*Progress)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change(&s.progress)
}

func (s *Syncer) begin() {
	s.update(func(p *Progress) {
		*p = Progress{Running: true, Phase: PhaseConnecting, LastSyncAt: p.LastSyncAt}
	})
}

func (s *Syncer) setPhase(phase string) { s.update(func(p *Progress) { p.Phase = phase }) }

// Each peer is an equal share of the percentage, because a peer's work is only
// known once it has answered.
func (s *Syncer) startPeer(i, n int, peer db.Peer) {
	s.update(func(p *Progress) {
		p.CurrentPeer = peer.Name
		if p.CurrentPeer == "" {
			p.CurrentPeer = peer.Address
		}
		p.Phase, p.peer, p.peers, p.peerDone, p.peerTotal = PhaseConnecting, i, n, 0, 0
		p.Percent = 100 * i / n
	})
}

func (s *Syncer) addWork(n int) {
	s.update(func(p *Progress) { p.Total, p.peerTotal = p.Total+n, n })
}

func (s *Syncer) workDone() {
	s.update(func(p *Progress) {
		p.Processed++
		p.peerDone++
		p.Percent = 100 * (p.peer*p.peerTotal + p.peerDone) / (p.peers * p.peerTotal)
	})
}

func (s *Syncer) addMedia(files int, bytes int64) {
	s.update(func(p *Progress) { p.MediaTotal, p.MediaTotalBytes = p.MediaTotal+files, p.MediaTotalBytes+bytes })
}

func (s *Syncer) mediaDone() { s.update(func(p *Progress) { p.MediaDone++ }) }

func (s *Syncer) mediaRead(bytes int64) { s.update(func(p *Progress) { p.MediaBytes += bytes }) }

func (s *Syncer) end(err error) {
	s.update(func(p *Progress) {
		p.Running, p.Phase, p.CurrentPeer = false, PhaseIdle, ""
		p.Percent, p.LastSyncAt = 100, time.Now().UTC()
		if err != nil {
			p.LastError = err.Error()
		}
	})
}
