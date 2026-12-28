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
	"strconv"
	"strings"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/downcharter"
	"serverus/internal/downloader"
	"serverus/internal/scanner"
)

const (
	readOnlyDownchart = "this node is read-only: generate difficulties on a read-write node"
	songInUse         = "the song is in use; close it in Clone Hero and try again"
)

// readOnly reports whether this node mirrors its peers, so it must not edit songs.
func (s *server) readOnly() bool { return s.cfg.Live().SyncMode == config.SyncReadOnly }

// downchartSong resolves {id} to a song and its path on disk, writing the error
// response on failure.
func (s *server) downchartSong(w http.ResponseWriter, r *http.Request) (song db.Song, root, full string, ok bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid song id")
		return
	}
	song, found, err := s.store.GetSong(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return
	}
	root = s.songsDirs()[song.GameID]
	if !found || root == "" || !s.cfg.Mode.IsActiveNode() {
		writeError(w, http.StatusNotFound, "song not found")
		return
	}
	full, info, err := resolve(root, song.FilePath)
	switch {
	case errors.Is(err, errUnsafePath):
		writeError(w, http.StatusBadRequest, "unsafe song path")
	case errors.Is(err, fs.ErrNotExist) || (err == nil && info.IsDir() != (song.FileType == "folder")):
		writeError(w, http.StatusConflict, "song changed on disk, rescan first")
	case err != nil:
		internalError(w, err)
	default:
		return song, root, full, true
	}
	return
}

// isFileError separates a failing disk from a chart the downcharter cannot handle.
func isFileError(err error) bool {
	var path *fs.PathError
	var link *os.LinkError
	return errors.As(err, &path) || errors.As(err, &link)
}

// inspectDownchart reports the existing and missing difficulties of a song.
func (s *server) inspectDownchart(w http.ResponseWriter, r *http.Request) {
	song, _, full, ok := s.downchartSong(w, r)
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
// none are named, and re-indexes the song so that peers fetch it.
func (s *server) generateDownchart(w http.ResponseWriter, r *http.Request) {
	if s.readOnly() {
		writeError(w, http.StatusForbidden, readOnlyDownchart)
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
	song, root, full, ok := s.downchartSong(w, r)
	if !ok {
		return
	}
	current, err := scanner.ScanOne(song.GameID, os.DirFS(root), song.FilePath, song.FileType == "folder")
	if err != nil {
		internalError(w, err)
		return
	}
	if body.FileHash != "" && body.FileHash != current.FileHash {
		writeError(w, http.StatusConflict, "song changed since it was analyzed; rescan, then try again")
		return
	}
	result, err := downcharter.Generate(full, want)
	switch {
	case err != nil && isFileError(err):
		internalError(w, err)
		return
	case err != nil: // nothing was written
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	generated := []generatedLevel{}
	for _, c := range result.Changes {
		for _, n := range c.Counts {
			generated = append(generated, generatedLevel{c.Name, n})
		}
	}
	if len(result.Changes) > 0 {
		current, err = s.commitDownchart(context.WithoutCancel(r.Context()), song, root, full, result)
		var link *os.LinkError
		switch {
		case diskspace.IsDiskFull(err):
			writeError(w, http.StatusInsufficientStorage, err.Error())
			return
		case errors.As(err, &link):
			s.logger.Warn("downchart could not replace the song", "song_id", song.ID, "err", err)
			writeError(w, http.StatusConflict, songInUse)
			return
		case err != nil:
			internalError(w, err)
			return
		}
		s.logger.Info("difficulties generated", "game_id", song.GameID, "song_id", song.ID,
			"added", downloader.Summarize(result.Changes))
		s.triggerSync()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"song_id": song.ID, "file_hash": current.FileHash, "generated": generated,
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
	updated, err := song, staged.Commit()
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
