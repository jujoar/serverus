package syncer

import (
	"context"
	"log/slog"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
)

const bootstrapTimeout = 5 * time.Second

// Bootstrap takes the accounts and records of peers for a node that is joining,
// before it is set up, so that network users can sign in at once. Songs follow
// in the regular cycles. It reports whether any peer answered.
func Bootstrap(ctx context.Context, cfg *config.Config, store *db.DB, logger *slog.Logger, addresses []string) bool {
	s := newSyncer(cfg, store, logger)
	reached := false
	for _, address := range addresses {
		peerCtx, cancel := context.WithTimeout(ctx, bootstrapTimeout)
		state, err := s.fetchState(peerCtx, db.Peer{Address: address})
		cancel()
		if err == nil && state.SyncMode != config.SyncReadOnly {
			err = store.MergeCluster(ctx, state.Cluster, state.Tombstones)
		}
		if err != nil {
			s.logger.Warn("join: peer sync failed", "address", address, "err", err)
			continue
		}
		reached = true
	}
	return reached
}
