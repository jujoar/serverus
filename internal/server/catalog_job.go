package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"

	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/downloader"
	filehost "serverus/internal/downloader/resolve"
	"serverus/internal/recycle"
	"serverus/internal/visuals"
	"serverus/internal/visuals/mega"
	"serverus/internal/visuals/remote"
	"serverus/internal/visuals/sheets"
	"serverus/internal/visuals/ytdlp"
)

// catalogResult is what a finished catalog job did, or why it failed.
type catalogResult struct {
	Added     int    `json:"added,omitempty"`
	Present   int    `json:"present,omitempty"` // files already in Custom
	Skipped   int    `json:"skipped,omitempty"` // songs that kept their video
	Failed    int    `json:"failed,omitempty"`
	Unmatched int    `json:"unmatched,omitempty"`
	Detail    string `json:"detail,omitempty"` // what yt-dlp said
}

// catalogError is the code a job fails with, which the UI words.
type catalogError string

func (e catalogError) Error() string { return string(e) }

// catalogCode names the reason of a failed job.
func catalogCode(err error) string {
	var coded catalogError
	switch {
	case errors.As(err, &coded):
		return string(coded)
	case diskspace.IsDiskFull(err):
		return "visual_disk_full"
	case errors.Is(err, mega.ErrQuota):
		return "mega_quota"
	case errors.Is(err, mega.ErrKey):
		return "mega_key"
	case errors.Is(err, remote.ErrGone):
		return "catalog_unshared"
	case errors.Is(err, remote.ErrList):
		return "catalog_list"
	case errors.Is(err, filehost.ErrNotAFile):
		return "catalog_not_file"
	case errors.Is(err, filehost.ErrManual) || errors.Is(err, filehost.ErrBlocked) || errors.Is(err, filehost.ErrRedirects):
		return "catalog_manual"
	case errors.Is(err, visuals.ErrType) || errors.Is(err, visuals.ErrEmpty):
		return "visual_type"
	case errors.Is(err, visuals.ErrZipUnsafe):
		return "merge_unsafe"
	case errors.Is(err, visuals.ErrZipTooBig) || errors.Is(err, remote.ErrTooLarge):
		return "merge_too_large"
	case errors.Is(err, ytdlp.ErrMissing):
		return "tools_missing"
	case errors.Is(err, ytdlp.ErrNoVideo) || errors.Is(err, ytdlp.ErrURL):
		return "catalog_video"
	case errors.Is(err, recycle.ErrUnavailable) || errors.Is(err, recycle.ErrFailed):
		return recycleCode(err)
	case errors.Is(err, errSongChanged) || errors.Is(err, fs.ErrNotExist):
		return "song_changed"
	}
	return "catalog_download"
}

// runCatalogJob downloads one catalog entry and puts it where it belongs.
func (s *server) runCatalogJob(ctx context.Context, d db.Download, run downloader.Run) error {
	var job catalogJob
	if json.Unmarshal([]byte(d.Meta), &job) != nil || job.URL == "" {
		return catalogError("catalog_gone")
	}
	if needsSongs(job.Target) && s.readOnly() {
		return catalogError("read_only_node")
	}
	var result catalogResult
	var err error
	switch {
	case sheets.IsFolder(job.URL) && job.Target != targetVideo:
		err = s.runFolder(ctx, d.Title, job, run, &result)
	case job.Target == targetVideo:
		err = s.runVideoJob(ctx, d, job, run, &result)
	case job.Target == sheets.TargetPack:
		err = s.runPackJob(ctx, d, job, run, &result)
	default:
		err = s.runVisualJob(ctx, d, job, run)
	}
	if err != nil && ctx.Err() != nil {
		return err // cancelled, or shutting down
	}
	if raw, marshalErr := json.Marshal(result); marshalErr == nil && result != (catalogResult{}) {
		if noteErr := s.store.SetDownloadNote(context.WithoutCancel(ctx), d.ID, string(raw)); noteErr != nil {
			s.logger.Error("record catalog result", "err", noteErr)
		}
	}
	if err != nil {
		s.logger.Warn("catalog download failed", "title", d.Title, "target", job.Target, "err", err)
		return catalogError(catalogCode(err))
	}
	return nil
}

// commitReader ends the time to cancel once its source has been read to the end,
// so that a cancelled file is never put in place.
type commitReader struct {
	r      io.Reader
	commit func() bool
}

func (c commitReader) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	if errors.Is(err, io.EOF) && !c.commit() {
		return n, context.Canceled
	}
	return n, err
}
