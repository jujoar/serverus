package server

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/scanner"
	"serverus/internal/visuals"
	"serverus/internal/visuals/sheets"
)

const videoTemp = scanner.TempPrefix + "ytdlp-"

// youTubeVideo downloads a video with yt-dlp into a temporary folder below root.
// cleanup removes that folder.
func (s *server) youTubeVideo(ctx context.Context, link, root string, run downloader.Run) (file string, cleanup func(), err error) {
	if s.tools == nil {
		return "", nil, catalogError("tools_missing")
	}
	release, err := s.tools.Use(ctx)
	if err != nil {
		return "", nil, err
	}
	defer release()
	// Left by a run that was stopped; only one download runs at a time.
	if entries, err := os.ReadDir(root); err == nil {
		for _, e := range entries {
			if e.IsDir() && strings.HasPrefix(e.Name(), videoTemp) {
				os.RemoveAll(filepath.Join(root, e.Name()))
			}
		}
	}
	if err := roomOn(root, 0); err != nil {
		return "", nil, err
	}
	dir, err := os.MkdirTemp(root, videoTemp+"*")
	if err != nil {
		return "", nil, err
	}
	cleanup = func() { os.RemoveAll(dir) }
	if file, err = s.tools.Download(ctx, link, dir, run.Progress); err != nil {
		cleanup()
		return "", nil, err
	}
	return file, cleanup, nil
}

// songVideoFile downloads the video of a timecode, from YouTube or as a file,
// next to the songs, where scans ignore it.
func (s *server) songVideoFile(ctx context.Context, d db.Download, job catalogJob, root string, run downloader.Run) (file, name string, cleanup func(), err error) {
	if host, _ := sheets.Classify(job.URL); host == sheets.HostYouTube {
		file, cleanup, err = s.youTubeVideo(ctx, job.URL, root, run)
		return file, "video.mp4", cleanup, err
	}
	remote, err := s.fetchRemote(ctx, job.URL, d.Title, maxVideoUpload, run.Progress)
	if err != nil {
		return "", "", nil, err
	}
	defer remote.close()
	if name, err = visuals.SongVideoName(remote.name); err != nil {
		return "", "", nil, err
	}
	if err := roomOn(root, remote.size); err != nil {
		return "", "", nil, err
	}
	visuals.Sweep(root, "video")
	file, _, err = visuals.WriteTemp(root, "video", remote)
	if err != nil {
		return "", "", nil, err
	}
	return file, name, func() { os.Remove(file) }, nil
}

// runVideoJob gives a song its video and the timecode's video_start_time.
func (s *server) runVideoJob(ctx context.Context, d db.Download, job catalogJob, run downloader.Run, result *catalogResult) error {
	root := s.songsDirs()["clone-hero"]
	song, found, err := s.store.GetSong(ctx, job.SongID)
	switch {
	case err != nil:
		return err
	case !found || root == "" || song.FilePath != job.Path:
		return errSongChanged
	case song.FileType != "folder":
		return catalogError("video_sng")
	}
	file, name, cleanup, err := s.songVideoFile(ctx, d, job, root, run)
	if err != nil {
		// What yt-dlp said, such as "Video unavailable".
		if line, _, ok := strings.Cut(err.Error(), ": exit status"); ok && strings.HasPrefix(line, "ERROR:") {
			result.Detail = line[:min(len(line), 300)]
		}
		return err
	}
	defer cleanup()
	if !run.Commit() {
		return nil
	}
	ctx = context.WithoutCancel(ctx)
	if err := s.installCatalogVideo(ctx, root, song, file, name, job.Offset); err != nil {
		return err
	}
	result.Added = 1
	s.triggerSync()
	if err := s.store.SetDownloadPath(ctx, d.ID, song.FilePath); err != nil {
		s.logger.Error("record download path", "err", err)
	}
	return nil
}

// installCatalogVideo replaces the song's video and offset, and re-indexes it.
func (s *server) installCatalogVideo(ctx context.Context, root string, song db.Song, file, name string, offset *int) error {
	defer scanner.Lock()()
	full, err := songFolder(root, song.FilePath)
	if err != nil {
		return err
	}
	_, replaced, err := visuals.FindSongVideo(full)
	if err != nil {
		return err
	}
	if err := visuals.InstallSongVideo(file, full, name, s.discard); err != nil {
		return err
	}
	// Without an offset in the sheet, that of a replaced video would be wrong.
	if offset != nil || replaced {
		start := 0
		if offset != nil {
			start = *offset
		}
		if _, err := visuals.SetStartMS(full, start); err != nil {
			return err
		}
	}
	updated, err := scanner.ScanOne(song.GameID, os.DirFS(root), song.FilePath, true)
	if err != nil {
		return err
	}
	return s.store.UpsertSong(ctx, updated)
}
