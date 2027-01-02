package server

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"serverus/internal/db"
	"serverus/internal/scanner"
)

var errUnsafePath = errors.New("unsafe song path")

// download sends a .sng file as is, or a folder song as a ZIP built on the fly.
func (s *server) download(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("songId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid song id")
		return
	}
	_, root, songs, ok := s.gameSongs(w, r)
	if !ok {
		return
	}
	i := slices.IndexFunc(songs, func(song db.Song) bool { return song.ID == id })
	if i < 0 {
		writeError(w, http.StatusNotFound, "song not found")
		return
	}
	song := songs[i]

	full, info, err := resolve(root, song.FilePath)
	switch {
	case errors.Is(err, errUnsafePath):
		writeError(w, http.StatusBadRequest, "unsafe song path")
	case errors.Is(err, fs.ErrNotExist):
		writeError(w, http.StatusNotFound, "song file not found")
	case err != nil:
		internalError(w, err)
	case info.IsDir() != (song.FileType == "folder"):
		writeError(w, http.StatusNotFound, "song file not found")
	case info.IsDir():
		serveZip(w, r, full, path.Base(song.FilePath)+".zip", nil)
	default:
		serveFile(w, r, full, info)
	}
}

// resolve joins a stored slash path to root, rejecting anything that could leave it.
// Symlinks and junctions below root are rejected; root itself may be one.
func resolve(root, rel string) (string, fs.FileInfo, error) {
	local := filepath.FromSlash(rel)
	if rel == "." || strings.Contains(rel, `\`) || !fs.ValidPath(rel) || !filepath.IsLocal(local) {
		return "", nil, errUnsafePath
	}
	full := root
	var info fs.FileInfo
	parts := strings.Split(rel, "/")
	for i, part := range parts {
		full = filepath.Join(full, part)
		var err error
		if info, err = os.Lstat(full); err != nil {
			return "", nil, err
		}
		// A junction is neither a symlink nor a directory, so parents must be real directories.
		if info.Mode()&fs.ModeSymlink != 0 || (i < len(parts)-1 && !info.IsDir()) {
			return "", nil, errUnsafePath
		}
	}
	return full, info, nil
}

func attachment(w http.ResponseWriter, contentType, name string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
}

func serveFile(w http.ResponseWriter, r *http.Request, full string, info fs.FileInfo) {
	f, err := os.Open(full)
	if err != nil {
		internalError(w, err)
		return
	}
	defer f.Close()
	attachment(w, "application/octet-stream", info.Name())
	http.ServeContent(w, r, info.Name(), info.ModTime(), f) // streams, supports Range
}

// serveZip streams dir's files, named relative to dir, without compression
// (song audio is already compressed). leaveOut, if set, drops files by their
// path below dir.
func serveZip(w http.ResponseWriter, r *http.Request, dir, name string, leaveOut func(string) bool) {
	fsys := os.DirFS(dir)
	// List first so that listing errors can still produce a JSON response.
	var files []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		// Temporary and backup files are not part of the song, nor of its hash.
		if err == nil && p != "." && strings.HasPrefix(d.Name(), scanner.TempPrefix) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if err != nil || d.IsDir() {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symlink in song folder: %q", p)
		}
		if leaveOut == nil || !leaveOut(p) {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		internalError(w, err)
		return
	}

	attachment(w, "application/zip", name)
	if r.Method == http.MethodHead {
		return
	}
	zw := zip.NewWriter(w)
	for _, p := range files {
		if err := addToZip(zw, fsys, p); err != nil {
			// The status is already sent: drop the connection so the client sees a failure.
			log.Printf("zip %q: %v", dir, err)
			panic(http.ErrAbortHandler)
		}
	}
	if err := zw.Close(); err != nil {
		log.Printf("zip %q: %v", dir, err)
		panic(http.ErrAbortHandler)
	}
}

func addToZip(zw *zip.Writer, fsys fs.FS, name string) error {
	f, err := fsys.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	out, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
	if err != nil {
		return err
	}
	_, err = io.Copy(out, f)
	return err
}
