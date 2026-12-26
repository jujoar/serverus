package auth

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"serverus/internal/db"
)

func TestPassword(t *testing.T) {
	const pw = "correct horse"
	hash, err := HashPassword(pw)
	if err != nil || !strings.HasPrefix(hash, "pbkdf2_sha256$210000$") {
		t.Fatalf("hash = %q, %v", hash, err)
	}
	if other, _ := HashPassword(pw); other == hash {
		t.Error("salt was reused")
	}
	if !VerifyPassword(pw, hash) {
		t.Error("right password rejected")
	}
	if VerifyPassword("wrong horse", hash) {
		t.Error("wrong password accepted")
	}

	i := strings.LastIndex(hash, "$") + 1
	flipped := "A"
	if hash[i] == 'A' {
		flipped = "B"
	}
	for _, bad := range []string{
		hash[:i] + flipped + hash[i+1:],            // tampered hash
		hash[:i],                                   // empty hash
		strings.Replace(hash, "210000", "1", 1),    // tampered iterations
		strings.Replace(hash, "210000", "-1", 1),   // invalid iterations
		strings.Replace(hash, "sha256", "sha1", 1), // unknown scheme
		"", pw,
	} {
		if VerifyPassword(pw, bad) {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestToken(t *testing.T) {
	a, b := GenerateSessionToken(), GenerateSessionToken()
	if raw, err := base64.RawURLEncoding.DecodeString(a); err != nil || len(raw) != 32 || a == b {
		t.Fatalf("tokens %q %q: %v", a, b, err)
	}
	const abc = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := HashToken("abc"); got != abc {
		t.Errorf("HashToken = %q", got)
	}
}

func TestUserContext(t *testing.T) {
	if _, ok := UserFromContext(context.Background()); ok {
		t.Error("user in empty context")
	}
	u, ok := UserFromContext(WithUser(context.Background(), db.User{ID: 7}))
	if !ok || u.ID != 7 {
		t.Errorf("got %+v, %v", u, ok)
	}
}
