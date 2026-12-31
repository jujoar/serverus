package server

import (
	"net/http"
	"slices"
	"strings"

	"serverus/internal/auth"
	"serverus/internal/db"
)

// Accepted preference values; "" unsets one. The themes are those of
// web/src/hooks/useTheme.ts.
var (
	themes    = []string{"studio-teal", "light", "midnight-stage", "obsidian-amber", "high-contrast"}
	languages = []string{"en", "es", "pt", "fr", "ja"}
)

// sessionUserView is the logged-in user's own view: the public one plus their
// preferences, which other users never see.
type sessionUserView struct {
	userView
	Preferences db.Preferences `json:"preferences"`
}

func viewSessionUser(u db.User) sessionUserView {
	return sessionUserView{userView: viewUser(u), Preferences: u.Preferences}
}

func (s *server) getPreferences(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	writeJSON(w, http.StatusOK, u.Preferences)
}

// updatePreferences changes only the fields sent. It works on read-only nodes
// too: these are account settings, not library changes.
func (s *server) updatePreferences(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Theme    *string `json:"theme"`
		Language *string `json:"language"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	// Both are checked before anything is saved.
	if !validPreference(w, "theme", req.Theme, themes) || !validPreference(w, "language", req.Language, languages) {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	prefs, err := s.store.UpdateUserPreferences(r.Context(), u.ID, req.Theme, req.Language)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, prefs)
}

// validPreference writes a 400 and returns false for a value outside allowed.
func validPreference(w http.ResponseWriter, name string, value *string, allowed []string) bool {
	if value == nil || *value == "" || slices.Contains(allowed, *value) {
		return true
	}
	writeError(w, http.StatusBadRequest,
		name+" must be empty or one of: "+strings.Join(allowed, ", "))
	return false
}
