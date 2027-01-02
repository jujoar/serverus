package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"net/http"
	"path"
	"slices"
	"strconv"
	"time"

	"serverus/internal/db"
	"serverus/internal/mediasync"
	"serverus/internal/mesh"
	"serverus/internal/recycle"
	"serverus/internal/scanner"
	"serverus/internal/syncer"
)

type meshSyncer interface {
	Progress() syncer.Progress
	Trigger()
	Resolve(ctx context.Context, batchID int64, confirm bool) error
	Latencies() (map[string]syncer.Latency, bool)
	Ping()
}

// WithSyncer enables the mesh status, sync and bulk delete endpoints.
func WithSyncer(sy *syncer.Syncer) Option {
	return func(s *server) {
		if sy != nil {
			s.syncer = sy
		}
	}
}

func (s *server) songsDirs() map[string]string {
	if s.cfg.Server == nil {
		return nil
	}
	return s.cfg.Server.SongsDirs
}

// noticePeer alerts admins the first time a node syncs from this one.
func (s *server) noticePeer(ctx context.Context, nodeID string) {
	name := ""
	for _, node := range s.discovered() {
		if node.NodeID == nodeID {
			name = node.NodeName
		}
	}
	if err := s.store.NotifyPeerJoined(context.WithoutCancel(ctx), nodeID, name); err != nil {
		s.logger.Warn("peer notification failed", "err", err)
	}
}

// meshState sends a snapshot of this node, encrypted and then signed. A read-only
// node serves it too; its sync_mode tells peers to take only missing songs.
func (s *server) meshState(w http.ResponseWriter, r *http.Request) {
	s.noticePeer(r.Context(), peerNodeID(r.Context()))
	live := s.cfg.Live()
	state := syncer.State{NodeID: s.cfg.NodeID, NodeName: live.NodeName,
		SyncMode: live.SyncMode, Songs: []syncer.Song{}, Features: []string{mediasync.Feature}}
	for _, gameID := range slices.Sorted(maps.Keys(s.songsDirs())) {
		songs, err := s.store.ListSongsByGame(r.Context(), gameID)
		if err != nil {
			internalError(w, err)
			return
		}
		state.Songs = syncer.AppendWire(state.Songs, songs)
	}
	var err error
	if state.Tombstones, err = s.store.ListTombstones(r.Context(), time.Time{}); err == nil {
		state.Cluster, err = s.store.ExportCluster(r.Context())
	}
	if err != nil {
		internalError(w, err)
		return
	}
	s.writeSealed(w, r, state)
}

// writeSealed answers a peer with v as JSON, encrypted and then signed.
func (s *server) writeSealed(w http.ResponseWriter, r *http.Request, v any) {
	body, err := json.Marshal(v)
	var key []byte
	if err == nil {
		key, err = mesh.DecodeKey(s.cfg.NetworkKey)
	}
	nonce := r.Header.Get(mesh.HeaderNonce)
	var sealed []byte
	if err == nil {
		sealed, err = mesh.EncryptPayload(key, body, mesh.StateAAD(s.cfg.NetworkID, s.cfg.NodeID, nonce))
	}
	if err != nil {
		internalError(w, err)
		return
	}
	mesh.SignResponse(w.Header(), http.StatusOK, nonce, s.cfg.NodeID, key, sealed)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set(mesh.HeaderEncrypted, mesh.CipherAES256GCM)
	_, _ = w.Write(sealed) // a failed write is the peer's to notice: the signature covers it all
}

// meshDownload streams one indexed song. It is not signed: the peer checks the
// SHA-256 of the signed state. A folder's video is not part of it.
func (s *server) meshDownload(w http.ResponseWriter, r *http.Request) {
	gameID, rel := r.URL.Query().Get("game_id"), r.URL.Query().Get("rel_path")
	root := s.songsDirs()[gameID]
	if root == "" {
		writeError(w, http.StatusNotFound, "unknown game")
		return
	}
	songs, err := s.store.ListSongsByGame(r.Context(), gameID)
	if err != nil {
		internalError(w, err)
		return
	}
	i := slices.IndexFunc(songs, func(song db.Song) bool { return song.FilePath == rel })
	if i < 0 {
		writeError(w, http.StatusNotFound, "song not found")
		return
	}
	full, info, err := resolve(root, rel)
	s.sending.Add(1) // an update waits for it
	defer s.sending.Add(-1)
	switch {
	case errors.Is(err, errUnsafePath):
		writeError(w, http.StatusBadRequest, "unsafe song path")
	case errors.Is(err, fs.ErrNotExist) || (err == nil && info.IsDir() != (songs[i].FileType == "folder")):
		writeError(w, http.StatusNotFound, "song file not found")
	case err != nil:
		internalError(w, err)
	case info.IsDir():
		serveZip(w, r, full, path.Base(rel)+".zip", scanner.IsSongVideo)
	default:
		serveFile(w, r, full, info)
	}
}

func (s *server) meshStatus(w http.ResponseWriter, r *http.Request) {
	if s.syncer == nil {
		writeError(w, http.StatusServiceUnavailable, "sync is unavailable")
		return
	}
	batches, err := s.store.PendingBulkDeletes(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		syncer.Progress
		PendingBulkDeletes []db.BulkDelete `json:"pending_bulk_deletes"`
	}{s.syncer.Progress(), batches})
}

func (s *server) meshSync(w http.ResponseWriter, r *http.Request) {
	if s.syncer == nil || !s.cfg.HasNetwork() {
		writeError(w, http.StatusServiceUnavailable, "sync is unavailable")
		return
	}
	s.syncer.Trigger()
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "sync scheduled"})
}

// meshLatency asks for new latency measurements, which meshInfo then reports.
// It does not wait for them.
func (s *server) meshLatency(w http.ResponseWriter, _ *http.Request) {
	if s.syncer == nil || !s.cfg.HasNetwork() {
		writeError(w, http.StatusServiceUnavailable, "sync is unavailable")
		return
	}
	s.syncer.Ping()
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "measuring"})
}

func (s *server) resolveBulkDelete(confirm bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid batch id")
			return
		}
		if s.syncer == nil {
			writeError(w, http.StatusServiceUnavailable, "sync is unavailable")
			return
		}
		err = s.syncer.Resolve(context.WithoutCancel(r.Context()), id, confirm)
		switch {
		case errors.Is(err, syncer.ErrNoBatch):
			writeError(w, http.StatusNotFound, "no pending batch with that id")
		case errors.Is(err, recycle.ErrUnavailable) || errors.Is(err, recycle.ErrFailed):
			writeRecycleError(w, err)
		case err != nil:
			internalError(w, err)
		default:
			status := db.BatchCancelled
			if confirm {
				status = db.BatchConfirmed
			}
			writeJSON(w, http.StatusOK, map[string]any{"id": id, "status": status})
		}
	}
}
