package server

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/visuals"
)

// runPackJob streams a Performance Mode pack to a temporary file, and hands it
// to the merger, which extracts only the videos of songs the library has.
func (s *server) runPackJob(ctx context.Context, d db.Download, job catalogJob, run downloader.Run, result *catalogResult) error {
	root := s.songsDirs()["clone-hero"]
	if root == "" {
		return catalogError("song_changed")
	}
	file, err := s.fetchRemote(ctx, job.URL, d.Title, maxPackUpload, run.Progress)
	if err != nil {
		return err
	}
	defer file.close()
	if file.ext != ".zip" {
		return catalogError("catalog_not_zip")
	}
	if err := roomOn(root, file.size); err != nil {
		return err
	}
	visuals.Sweep(root, "merge")
	tmp, _, err := visuals.WriteTemp(root, "merge", file)
	if err != nil {
		return err
	}
	defer os.Remove(tmp) // already gone once merged
	if !run.Commit() {
		return nil
	}
	return s.mergePack(context.WithoutCancel(ctx), tmp, file.name, root, result)
}

// mergePack merges the pack at tmp into the songs, adding up what it did.
func (s *server) mergePack(ctx context.Context, tmp, name, root string, result *catalogResult) (err error) {
	src := &mergeSource{token: auth.GenerateSessionToken(), path: tmp, name: name, temp: true}
	if src.plan, err = s.planPack(ctx, src, root); err != nil {
		return err
	}
	result.Unmatched += len(src.plan.Unmatched)
	// One merge at a time: wait for one started by hand.
	for !s.merges.claim(src) {
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	merged, err := s.finishMerge(src, root, false)
	result.Added += merged.Added
	result.Skipped += merged.Skipped
	result.Failed += merged.Failed
	return err
}

// planPack is the dry run of a pack on this computer.
func (s *server) planPack(ctx context.Context, src *mergeSource, root string) (visuals.Plan, error) {
	zr, err := zip.OpenReader(src.path)
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return visuals.Plan{}, catalogError("merge_zip")
	}
	defer zr.Close()
	songs, hasVideo, err := s.packSongs(ctx, root)
	if err != nil {
		return visuals.Plan{}, err
	}
	return visuals.PlanZip(&zr.Reader, src.name, songs, hasVideo)
}
