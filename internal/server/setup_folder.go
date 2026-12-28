package server

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
)

// folderPicker asks the user for a folder; an empty path means cancelled.
type folderPicker func(context.Context) (string, error)

// isLoopback reports whether the request comes from this machine.
func isLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	return err == nil && ip != nil && ip.IsLoopback()
}

// localSetup limits h to requests from this machine while setup is still open.
func (s *server) localSetup(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isLoopback(r) {
			writeError(w, http.StatusForbidden, "only available on this computer")
			return
		}
		if s.setupAllowed(w, r) {
			h(w, r)
		}
	}
}

func (s *server) setupDefaults(w http.ResponseWriter, r *http.Request) {
	home, err := os.UserHomeDir()
	if err != nil {
		internalError(w, err)
		return
	}
	found := detectSongDirs(home, s.installDirs())
	dir, exists := filepath.Join(home, "Documents", "Clone Hero", "Songs"), false
	if i := slices.IndexFunc(found, func(d songDir) bool { return d.Exists }); i >= 0 {
		dir, exists = found[i].Path, true
	}
	host, _ := os.Hostname()
	nodeName, networkName := suggestNames(host, wifiSSID(r.Context()))
	writeJSON(w, http.StatusOK, map[string]any{
		"suggested_node_name": nodeName, "suggested_network_name": networkName,
		"clone_hero_songs_dir": dir, "exists": exists, "browse_supported": s.pickFolder != nil,
		"detected_dirs": found,
	})
}

func (s *server) browseFolder(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	if s.pickFolder == nil {
		writeError(w, http.StatusNotImplemented, "folder browsing is not supported on this system")
		return
	}
	path, err := s.pickFolder(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"path": path, "cancelled": path == ""})
}
