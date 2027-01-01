package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/downcharter"
	"serverus/internal/downloader"
	"serverus/internal/media"
	"serverus/internal/scanner"
)

const (
	readOnlyDownchart = "this node is read-only: generate difficulties on a read-write node"
	songInUse         = "the song is in use; close it in Clone Hero and try again"
)

// readOnly reports whether this node mirrors its peers, so it must not edit songs.
func (s *server) readOnly() bool { return s.cfg.Live().SyncMode == config.SyncReadOnly }

// isFileError separates a failing disk from a chart the downcharter cannot handle.
func isFileError(err error) bool {
	var path *fs.PathError
	var link *os.LinkError
	return errors.As(err, &path) || errors.As(err, &link)
}

// inspectDownchart reports the existing and missing difficulties of a song.
func (s *server) inspectDownchart(w http.ResponseWriter, r *http.Request) {
	release := media.Shared()
	defer release()
	_, song, full, ok := s.librarySong(w, r)
	if !ok {
		return
	}
	out := struct {
		SongID    int64                    `json:"song_id"`
		Format    string                   `json:"format"`
		FileHash  string                   `json:"file_hash"`
		Supported bool                     `json:"supported"`
		Reason    string                   `json:"reason,omitempty"`
		ReadOnly  bool                     `json:"read_only"`
		Files     []downcharter.FileReport `json:"files"`
	}{SongID: song.ID, Format: song.FileType, FileHash: song.FileHash,
		ReadOnly: s.readOnly(), Files: []downcharter.FileReport{}}
	report, err := downcharter.Inspect(full)
	switch {
	case err == nil:
		out.Supported, out.Files = true, report.Files
	case isFileError(err):
		internalError(w, err)
		return
	default:
		out.Reason = err.Error()
	}
	writeJSON(w, http.StatusOK, out)
}

type generatedLevel struct {
	File string `json:"file"`
	downcharter.Count
}

// generateDownchart writes the requested missing difficulties, all of them if
// none are named, and re-indexes the song so that peers fetch it. The answer
// holds the song as it is now listed.
func (s *server) generateDownchart(w http.ResponseWriter, r *http.Request) {
	if s.readOnly() {
		writeErrorCode(w, http.StatusForbidden, "read_only_node", readOnlyDownchart)
		return
	}
	var body struct {
		Levels   []string `json:"levels"`
		FileHash string   `json:"file_hash"` // optional: refuse if the song changed since
	}
	if !readOptionalJSON(w, r, &body) {
		return
	}
	want, ok := parseLevels(body.Levels)
	if !ok {
		writeError(w, http.StatusBadRequest, "levels must be Hard, Medium or Easy")
		return
	}
	// Held to the end: no scan, deletion or peer sync may move the song meanwhile.
	defer scanner.Lock()()
	root, song, full, ok := s.librarySong(w, r)
	if !ok {
		return
	}
	current, err := scanner.ScanOne(song.GameID, os.DirFS(root), song.FilePath, song.FileType == "folder")
	if err != nil {
		internalError(w, err)
		return
	}
	if body.FileHash != "" && body.FileHash != current.FileHash {
		writeErrorCode(w, http.StatusConflict, "song_changed",
			"song changed since it was analyzed; rescan, then try again")
		return
	}
	// Read before the charts are rewritten, for the setlists that name them.
	before, err := readChartHashes(root, song)
	if err != nil {
		s.logger.Debug("chart not hashed", "file_path", song.FilePath, "err", err)
	}
	result, err := downcharter.Generate(full, want)
	switch {
	case err != nil && isFileError(err):
		internalError(w, err)
		return
	case err != nil: // nothing was written
		writeErrorCode(w, http.StatusUnprocessableEntity, "downchart_unsupported", err.Error())
		return
	}
	ctx := context.WithoutCancel(r.Context())
	if len(result.Changes) == 0 {
		// A song changed by hand is listed as it is, so that it is not offered again.
		if current.FileHash != song.FileHash {
			if err := s.store.UpsertSong(ctx, current); err != nil {
				internalError(w, err)
				return
			}
			s.triggerSync()
		}
		writeErrorCode(w, http.StatusConflict, "downchart_complete", "the song has no difficulties to generate")
		return
	}
	updated, err := s.commitDownchart(ctx, song, root, full, result)
	var link *os.LinkError
	switch {
	case diskspace.IsDiskFull(err):
		writeErrorCode(w, http.StatusInsufficientStorage, "downchart_disk_full", err.Error())
		return
	case errors.As(err, &link):
		s.logger.Warn("downchart could not replace the song", "song_id", song.ID, "err", err)
		writeErrorCode(w, http.StatusConflict, "song_in_use", songInUse)
		return
	case err != nil:
		internalError(w, err)
		return
	}
	s.logger.Info("difficulties generated", "game_id", song.GameID, "song_id", song.ID,
		"added", downloader.Summarize(result.Changes))
	updated.ID = song.ID
	s.followDownchart(ctx, root, updated, before)
	s.triggerSync()

	listed := listedSong(updated)
	plain(&listed.Title, &listed.Artist, &listed.Album, &listed.Charter)
	if _, err := s.describeCharts(ctx, root, []db.Song{updated}, []*manifestSong{&listed}); err != nil {
		internalError(w, err)
		return
	}
	generated := []generatedLevel{}
	for _, c := range result.Changes {
		for _, n := range c.Counts {
			generated = append(generated, generatedLevel{c.Name, n})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"song_id": song.ID, "file_hash": updated.FileHash, "generated": generated, "song": listed,
	})
}

// commitDownchart replaces the song's files and re-indexes it. If either step
// fails, the originals are put back. The caller holds scanner.Lock.
func (s *server) commitDownchart(ctx context.Context, song db.Song, root, full string, result *downcharter.Result) (db.Song, error) {
	targets := backupTargets(full, result)
	var need uint64
	for _, target := range targets {
		info, err := os.Stat(target)
		if err != nil {
			return song, err
		}
		need += 2 * uint64(info.Size()) // new file, and a backup that may be a copy
	}
	if err := checkSpace(root, need); diskspace.IsDiskFull(err) {
		return song, err
	}
	staged, err := result.Stage(root)
	if err != nil {
		return song, err
	}
	defer staged.Discard()
	backup, err := backupFiles(root, targets)
	if err != nil {
		return song, err
	}
	// Waits for a player or a survey reading the song, which Windows would not replace.
	release := media.Exclusive()
	err = staged.Commit()
	release()
	updated := song
	if err == nil {
		updated, err = scanner.ScanOne(song.GameID, os.DirFS(root), song.FilePath, song.FileType == "folder")
	}
	if err == nil {
		err = s.store.UpsertSong(ctx, updated) // a new hash bumps modified_at for peers
	}
	if err != nil {
		if restoreErr := backup.restore(); restoreErr != nil {
			return song, fmt.Errorf("%w; originals kept in %s: %v", err, backup.dir, restoreErr)
		}
	}
	os.RemoveAll(backup.dir)
	return updated, err
}

// readOptionalJSON is readJSON for a body that may be left out.
func readOptionalJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBody))
	if err == nil && len(strings.TrimSpace(string(body))) > 0 {
		err = json.Unmarshal(body, v)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

// parseLevels returns nil, meaning every missing level, for no names.
func parseLevels(names []string) (out []downcharter.Level, ok bool) {
	for _, name := range names {
		found := false
		for _, l := range []downcharter.Level{downcharter.Hard, downcharter.Medium, downcharter.Easy} {
			if strings.EqualFold(name, l.String()) {
				out, found = append(out, l), true
			}
		}
		if !found {
			return nil, false
		}
	}
	return out, true
}
