package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"serverus/internal/auth"
	"serverus/internal/config"
	"serverus/internal/db"
)

const prefsURL = "/api/me/preferences"

func wantPreferences(t *testing.T, rec *httptest.ResponseRecorder, want db.Preferences) {
	t.Helper()
	wantStatus(t, rec, http.StatusOK)
	var got db.Preferences
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got != want {
		t.Errorf("got %s (%v), want %+v", rec.Body, err, want)
	}
}

func TestPreferences(t *testing.T) {
	h, store := authSetup(t)
	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	_, user := newSession(t, store, "carol", db.RoleUser, time.Hour)
	_, expired := newSession(t, store, "old", db.RoleUser, -time.Hour)

	for _, token := range []string{"", expired, "nonsense"} {
		wantStatus(t, send(h, "GET", prefsURL, token, ""), http.StatusUnauthorized)
		wantStatus(t, send(h, "PATCH", prefsURL, token, `{"theme":"light"}`), http.StatusUnauthorized)
	}

	wantPreferences(t, send(h, "GET", prefsURL, user, ""), db.Preferences{})
	wantPreferences(t, send(h, "PATCH", prefsURL, user, `{"theme":"light"}`), db.Preferences{Theme: "light"})
	both := db.Preferences{Theme: "light", Language: "ja"}
	wantPreferences(t, send(h, "PATCH", prefsURL, user, `{"language":"ja"}`), both)
	wantPreferences(t, send(h, "PATCH", prefsURL, user, `{}`), both)
	wantPreferences(t, send(h, "PATCH", prefsURL, user, `{"theme":null}`), both)

	for _, body := range []string{
		`{"theme":"neon"}`, `{"language":"de"}`, `{"theme":"LIGHT"}`, `{"theme":5}`, `not json`,
		`{"theme":"high-contrast","language":"xx"}`, // nothing is saved if either is bad
	} {
		rec := send(h, "PATCH", prefsURL, user, body)
		wantStatus(t, rec, http.StatusBadRequest)
		if !strings.Contains(rec.Body.String(), `"error"`) {
			t.Errorf("%s: no error message in %s", body, rec.Body)
		}
	}
	wantPreferences(t, send(h, "GET", prefsURL, user, ""), both)

	// Another account has its own, and the admin role works too.
	wantPreferences(t, send(h, "GET", prefsURL, admin, ""), db.Preferences{})
	wantPreferences(t, send(h, "PATCH", prefsURL, admin, `{"theme":"obsidian-amber"}`), db.Preferences{Theme: "obsidian-amber"})
	wantPreferences(t, send(h, "PATCH", prefsURL, user, `{"theme":""}`), db.Preferences{Language: "ja"})

	for _, theme := range themes {
		wantStatus(t, send(h, "PATCH", prefsURL, user, `{"theme":"`+theme+`"}`), http.StatusOK)
	}
	for _, language := range languages {
		wantStatus(t, send(h, "PATCH", prefsURL, user, `{"language":"`+language+`"}`), http.StatusOK)
	}

	// The bootstrap carries them; the user list does not.
	me := send(h, "GET", "/api/auth/me", admin, "")
	wantStatus(t, me, http.StatusOK)
	if !strings.Contains(me.Body.String(), `"preferences":{"theme":"obsidian-amber","language":""}`) {
		t.Errorf("me lacks preferences: %s", me.Body)
	}
	if list := send(h, "GET", "/api/users", admin, ""); strings.Contains(list.Body.String(), "preferences") {
		t.Errorf("user list leaks preferences: %s", list.Body)
	}
}

// A second login, as on another device, sees what the first one saved.
func TestPreferencesFollowTheAccount(t *testing.T) {
	h, store := authSetup(t)
	newSession(t, store, "boss", db.RoleAdmin, time.Hour) // login needs a set-up node
	hash, err := auth.HashPassword("long password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateUser(context.Background(), "carol", hash, db.RoleUser); err != nil {
		t.Fatal(err)
	}
	login := func() (token, body string) {
		t.Helper()
		rec := send(h, "POST", "/api/auth/login", "", `{"username":"carol","password":"long password"}`)
		wantStatus(t, rec, http.StatusOK)
		var res struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		return res.Token, rec.Body.String()
	}
	first, _ := login()
	wantStatus(t, send(h, "PATCH", prefsURL, first, `{"theme":"midnight-stage"}`), http.StatusOK)
	second, body := login()
	if !strings.Contains(body, `"theme":"midnight-stage"`) {
		t.Errorf("login lacks preferences: %s", body)
	}
	wantPreferences(t, send(h, "GET", prefsURL, second, ""), db.Preferences{Theme: "midnight-stage"})
}

func TestPreferencesOnReadOnlyNode(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	h := New(&config.Config{Mode: config.ModeNode, SyncMode: config.SyncReadOnly, Server: &config.ServerConfig{
		SongsDirs: map[string]string{"clone-hero": t.TempDir()},
	}}, store)
	_, user := newSession(t, store, "carol", db.RoleUser, time.Hour)
	wantPreferences(t, send(h, "PATCH", prefsURL, user, `{"theme":"light"}`), db.Preferences{Theme: "light"})
}

// Exactly the codes web/src/i18n has dictionaries for, and "" for the browser's.
func TestPreferenceLanguages(t *testing.T) {
	h, store := authSetup(t)
	_, user := newSession(t, store, "carol", db.RoleUser, time.Hour)

	for _, language := range []string{"en", "es", "ja", "pt", "fr", ""} {
		rec := send(h, "PATCH", prefsURL, user, `{"language":"`+language+`"}`)
		wantPreferences(t, rec, db.Preferences{Language: language})
	}
	for _, language := range []string{"de", "es-CR", "pt-BR", "EN", "auto"} {
		wantStatus(t, send(h, "PATCH", prefsURL, user, `{"language":"`+language+`"}`), http.StatusBadRequest)
	}
}
