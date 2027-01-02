package server

import (
	"archive/zip"
	"context"
	"errors"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"serverus/internal/auth"
	"serverus/internal/visuals"
)

const (
	maxPackUpload = 128 << 30
	// How much of a plan is listed; the counts are of all of it.
	shownMatches, shownUnmatched = 200, 50
)

// mergeSource is a previewed pack, waiting to be applied.
type mergeSource struct {
	token, path, name string
	temp              bool // an upload, removed once done with
	plan              visuals.Plan
}

func (m *mergeSource) discard() {
	if m != nil && m.temp {
		os.Remove(m.path)
	}
}

type mergePreview struct {
	Token            string          `json:"token"`
	Name             string          `json:"name"`
	Matched          int             `json:"matched"`
	WithVideo        int             `json:"with_video"`
	Unmatched        int             `json:"unmatched"`
	Bytes            int64           `json:"bytes"`     // without replacing videos
	BytesAll         int64           `json:"bytes_all"` // replacing them
	Matches          []visuals.Match `json:"matches"`
	UnmatchedFolders []string        `json:"unmatched_folders"`
}

// localPack reads the path of a .zip on this computer, writing the error
// response if it names none.
func localPack(w http.ResponseWriter, r *http.Request) (string, bool) {
	if !requireJSON(w, r) {
		return "", false
	}
	var req struct {
		Path string `json:"path"`
	}
	if !readJSON(w, r, &req) {
		return "", false
	}
	path := filepath.Clean(strings.Trim(strings.TrimSpace(req.Path), `"`))
	// Not a network or device path: opening one would sign in to its server.
	if filepath.IsAbs(path) && !strings.HasPrefix(filepath.ToSlash(path), "//") && strings.EqualFold(filepath.Ext(path), ".zip") {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, true
		}
	}
	writeErrorCode(w, http.StatusBadRequest, "merge_source", "not a .zip file on this computer")
	return "", false
}

// packSource takes the pack of a preview: a path on this computer, or an upload.
func (s *server) packSource(w http.ResponseWriter, r *http.Request, songsDir string) (*mergeSource, bool) {
	if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "multipart/form-data" {
		path, ok := localPack(w, r)
		return &mergeSource{path: path, name: filepath.Base(path)}, ok
	}
	parts, ok := uploadReader(w, r, maxPackUpload)
	if !ok || !roomFor(w, r, songsDir) {
		return nil, false
	}
	part, ok := filePart(w, parts)
	if !ok {
		return nil, false
	}
	s.importing.Add(1)
	defer s.importing.Add(-1)
	visuals.Sweep(songsDir, "merge")
	tmp, _, err := visuals.WriteTemp(songsDir, "merge", part)
	if err != nil {
		s.writeUploadError(w, err)
		return nil, false
	}
	return &mergeSource{path: tmp, name: part.FileName(), temp: true}, true
}

// packSongs is the folder songs a pack can be merged into, and whether one has a
// video already.
func (s *server) packSongs(ctx context.Context, root string) ([]visuals.LibrarySong, func(visuals.LibrarySong) bool, error) {
	songs, err := s.store.ListSongsByGame(ctx, "clone-hero")
	if err != nil {
		return nil, nil, err
	}
	out := []visuals.LibrarySong{}
	for _, song := range songs {
		if song.FileType == "folder" {
			out = append(out, visuals.LibrarySong{ID: song.ID, Path: song.FilePath, Title: song.Title, Artist: song.Artist, Charter: song.Charter})
		}
	}
	return out, func(song visuals.LibrarySong) bool {
		full, info, err := resolve(root, song.Path)
		if err != nil || !info.IsDir() {
			return false
		}
		_, found, err := visuals.FindSongVideo(full)
		return err == nil && found
	}, nil
}

// mergeTarget is the songs folder merges write into, writing the error response
// where there can be none.
func (s *server) mergeTarget(w http.ResponseWriter) (string, bool) {
	root := s.songsDirs()["clone-hero"]
	switch {
	case s.readOnly():
		writeErrorCode(w, http.StatusForbidden, "read_only_node", "this node is read-only: edit songs on a read-write node")
	case root == "" || !s.cfg.Mode.IsActiveNode():
		writeError(w, http.StatusNotFound, "unknown game")
	case s.merges.running():
		writeErrorCode(w, http.StatusConflict, "merge_busy", "a merge is running")
	default:
		return root, true
	}
	return "", false
}

// previewMerge is the dry run of a pack: nothing is extracted.
func (s *server) previewMerge(w http.ResponseWriter, r *http.Request) {
	root, ok := s.mergeTarget(w)
	if !ok {
		return
	}
	src, ok := s.packSource(w, r, root)
	if !ok {
		return
	}
	kept := false
	defer func() {
		if !kept {
			src.discard()
		}
	}()
	zr, err := zip.OpenReader(src.path)
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		writeErrorCode(w, http.StatusUnprocessableEntity, "merge_zip", "the file is not a readable .zip")
		return
	}
	defer zr.Close()
	songs, hasVideo, err := s.packSongs(r.Context(), root)
	if err != nil {
		internalError(w, err)
		return
	}
	src.plan, err = visuals.PlanZip(&zr.Reader, src.name, songs, hasVideo)
	switch {
	case errors.Is(err, visuals.ErrZipUnsafe):
		writeErrorCode(w, http.StatusUnprocessableEntity, "merge_unsafe", err.Error())
		return
	case errors.Is(err, visuals.ErrZipTooBig):
		writeErrorCode(w, http.StatusUnprocessableEntity, "merge_too_large", err.Error())
		return
	case err != nil:
		internalError(w, err)
		return
	}
	src.token, kept = auth.GenerateSessionToken(), true
	s.merges.hold(src)

	plan := src.plan
	view := mergePreview{Token: src.token, Name: src.name, Matched: len(plan.Matches), Unmatched: len(plan.Unmatched),
		Bytes: plan.Bytes(false), BytesAll: plan.Bytes(true),
		Matches:          slices.Clone(plan.Matches[:min(len(plan.Matches), shownMatches)]),
		UnmatchedFolders: plan.Unmatched[:min(len(plan.Unmatched), shownUnmatched)]}
	for _, m := range plan.Matches {
		if m.HasVideo {
			view.WithVideo++
		}
	}
	for i := range view.Matches {
		plain(&view.Matches[i].Title, &view.Matches[i].Artist)
	}
	writeJSON(w, http.StatusOK, view)
}
