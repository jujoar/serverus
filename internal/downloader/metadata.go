package downloader

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"serverus/internal/db"
	"serverus/internal/sngmeta"
)

// fillMetadata names a job queued without a title from the downloaded .sng.
// It is cosmetic, so a failure never fails the download.
func (w *Worker) fillMetadata(ctx context.Context, logger *slog.Logger, job db.Download, path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	meta, err := sngmeta.Read(f)
	if err != nil {
		return
	}
	clean := func(key string) string { return strings.TrimSpace(sngmeta.StripTags(meta[key])) }
	if clean("name") == "" {
		return
	}
	if err := w.store.SetDownloadMetadata(ctx, job.ID, clean("name"), clean("artist"), clean("charter")); err != nil {
		logger.Error("record download metadata", "err", err)
	}
}
