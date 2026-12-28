package server

import (
	"strings"
	"testing"

	"serverus/internal/db"
)

func TestUsernameCasingAPI(t *testing.T) {
	h, store := authSetup(t)
	_, token := newSession(t, store, "boss", db.RoleAdmin, sessionTTL)
	create := func(name string) string {
		return `{"username":"` + name + `","password":"password123","role":"user"}`
	}
	rec := send(h, "POST", "/api/users", token, create("  JuJoAr "))
	wantStatus(t, rec, 201)
	if !strings.Contains(rec.Body.String(), `"username":"JuJoAr"`) {
		t.Errorf("created: %s", rec.Body)
	}
	for _, name := range []string{"jujoar", "JUJOAR"} {
		rec := send(h, "POST", "/api/auth/login", "", `{"username":"`+name+`","password":"password123"}`)
		wantStatus(t, rec, 200)
		if !strings.Contains(rec.Body.String(), `"username":"JuJoAr"`) {
			t.Errorf("login as %s: %s", name, rec.Body)
		}
		wantStatus(t, send(h, "POST", "/api/users", token, create(name)), 409)
	}
}
