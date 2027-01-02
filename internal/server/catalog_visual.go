package server

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/downloader"
	"serverus/internal/visuals"
	"serverus/internal/visuals/sheets"
)

// roomOn fails if size more bytes would not fit on the drive of dir.
func roomOn(dir string, size int64) error {
	// A drive whose free space is unknown is tried: a full one still fails.
	if err := checkSpace(dir, uint64(max(size, 0))); errors.Is(err, diskspace.ErrInsufficientSpace) {
		return err
	}
	return nil
}

// runVisualJob puts a highway or a background, or an archive of them, into the
// Custom folder. Nothing there is ever replaced.
func (s *server) runVisualJob(ctx context.Context, d db.Download, job catalogJob, run downloader.Run) error {
	root := s.customDir()
	if root == "" {
		return catalogError("custom_missing")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	highway := job.Target == sheets.TargetHighway
	if host, _ := sheets.Classify(job.URL); host == sheets.HostYouTube {
		return s.runYouTubeBackground(ctx, d, job, root, run)
	}
	file, err := s.fetchRemote(ctx, job.URL, d.Title, maxVisualUpload, run.Progress)
	if err != nil {
		return err
	}
	defer file.close()
	if err := roomOn(root, file.size); err != nil {
		return err
	}
	visuals.Sweep(root, "catalog")
	if file.ext == ".zip" {
		tmp, _, err := visuals.WriteTemp(root, "catalog", file)
		if err != nil {
			return err
		}
		defer os.Remove(tmp)
		if !run.Commit() {
			return nil
		}
		zr, err := zip.OpenReader(tmp)
		if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
			return catalogError("merge_zip")
		}
		defer zr.Close()
		added, err := visuals.SaveZip(root, highway, &zr.Reader)
		s.logger.Info("catalog archive added", "title", d.Title, "files", added)
		return err
	}
	category, ok := visuals.CategoryFor(highway, file.name)
	if !ok {
		return visuals.ErrType
	}
	id, err := visuals.Save(root, category, file.name, commitReader{file, run.Commit})
	if err == nil {
		s.logger.Info("catalog visual added", "category", category, "id", id)
	}
	return err
}

// runYouTubeBackground saves a YouTube video as a video background.
func (s *server) runYouTubeBackground(ctx context.Context, d db.Download, job catalogJob, root string, run downloader.Run) error {
	file, cleanup, err := s.youTubeVideo(ctx, job.URL, root, run)
	if err != nil {
		return err
	}
	defer cleanup()
	if !run.Commit() {
		return nil
	}
	video, err := os.Open(file)
	if err != nil {
		return err
	}
	defer video.Close()
	_, err = visuals.Save(root, visuals.VideoBackgrounds, visuals.CleanName(d.Title+filepath.Ext(file)), io.Reader(video))
	return err
}
