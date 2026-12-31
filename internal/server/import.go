package server

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"

	"serverus/internal/downloader/archive"
	"serverus/internal/scanner"
)

const (
	// uploadHeader must be present on an upload. A multipart form can be posted
	// from another site without asking first; a request with a custom header cannot.
	uploadHeader   = "X-Serverus-Upload"
	maxImportFiles = 20
	maxImportBody  = 4 << 30
)

// What became of one imported file.
const (
	importImported  = "imported"
	importDuplicate = "duplicate" // the library already has its every chart
	importFailed    = "failed"
)

type importResult struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Code   string `json:"code,omitempty"` // why it failed
	Title  string `json:"title,omitempty"`
	Artist string `json:"artist,omitempty"`
	Songs  int    `json:"songs,omitempty"` // charts added
}

// importCharts adds uploaded .zip and .sng files to the library, one at a time
// as they arrive. Each file succeeds or fails on its own.
func (s *server) importCharts(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	if r.Header.Get(uploadHeader) == "" {
		writeError(w, http.StatusForbidden, "missing "+uploadHeader+" header")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBody)
	parts, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "expected a multipart upload")
		return
	}
	songsDir := s.cfg.Server.SongsDirs[gameID]
	s.importing.Add(1) // an update must not restart the server now
	defer s.importing.Add(-1)
	archive.Sweep(songsDir)

	results := []importResult{}
	for len(results) < maxImportFiles {
		part, err := parts.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			s.logger.Warn("import upload cut short", "game_id", gameID, "err", err)
			break
		}
		if part.FileName() == "" {
			continue
		}
		results = append(results, s.importFile(r.Context(), gameID, songsDir, part))
	}
	if len(results) == 0 {
		writeError(w, http.StatusBadRequest, "no file in the upload")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"game_id": gameID, "results": results})
}

func (s *server) importFile(ctx context.Context, gameID, songsDir string, part *multipart.Part) importResult {
	result := importResult{Name: part.FileName(), Status: importFailed}
	failed := func(err error) importResult {
		result.Code = archive.Code(err)
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			result.Code = archive.CodeTooLarge
		}
		s.logger.Warn("import failed", "game_id", gameID, "file", result.Name, "code", result.Code, "err", err)
		return result
	}
	if err := archive.Unsupported(result.Name); err != nil {
		return failed(err)
	}
	upload, err := archive.Receive(ctx, part, songsDir, -1, nil)
	if err != nil {
		return failed(err)
	}
	defer os.Remove(upload)

	// One at a time, so that two uploads of a chart cannot both find it missing.
	s.importMu.Lock()
	defer s.importMu.Unlock()
	staged, err := archive.Stage(ctx, upload, result.Name, songsDir)
	if err != nil {
		return failed(err)
	}
	defer staged.Discard()

	songs, err := s.store.ListSongsByGame(ctx, gameID)
	if err != nil {
		return failed(err)
	}
	known := make(map[string]bool, len(songs))
	for _, song := range songs {
		known[song.KnownHash()] = true
	}
	fsys, fresh := os.DirFS(songsDir), 0
	for _, song := range staged.Songs() {
		found, err := scanner.ScanOne(gameID, fsys, song.Path, song.Folder)
		if err != nil {
			return failed(&archive.Error{Code: archive.CodeCorrupt, Err: err})
		}
		if result.Title == "" {
			result.Title, result.Artist = found.Title, found.Artist
		}
		if !known[found.FileHash] {
			known[found.FileHash] = true
			fresh++
		} else if err := staged.Drop(song); err != nil {
			return failed(err)
		}
	}
	if fresh == 0 {
		result.Status = importDuplicate
		return result
	}
	if _, err := staged.Commit(); err != nil {
		return failed(err)
	}
	// The files are in place: list them even if the client has gone. The lock is
	// still held, so that the next upload of this chart finds it.
	if _, err := scanner.ScanAndSync(context.WithoutCancel(ctx), s.store, gameID, songsDir); err != nil {
		s.logger.Error("index imported songs", "game_id", gameID, "file", result.Name, "err", err)
	}
	result.Status, result.Songs = importImported, fresh
	return result
}
