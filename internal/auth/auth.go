// Package auth hashes passwords and session tokens and carries the current user.
package auth

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"serverus/internal/db"
)

const (
	scheme        = "pbkdf2_sha256"
	iterations    = 210_000
	maxIterations = 10_000_000 // bounds the work a bad stored hash can cause
	saltLen       = 16
	keyLen        = 32
	tokenLen      = 32
)

var b64 = base64.RawStdEncoding

// Password length bounds in bytes; the upper one keeps hashing cheap.
const (
	MinPasswordBytes = 8
	MaxPasswordBytes = 128
)

// ValidatePassword reports why password is not acceptable, or nil.
func ValidatePassword(password string) error {
	switch {
	case len(password) < MinPasswordBytes:
		return errors.New("password must have at least 8 bytes")
	case len(password) > MaxPasswordBytes:
		return errors.New("password must have at most 128 bytes")
	}
	return nil
}

// HashPassword returns "pbkdf2_sha256$<iters>$<salt_b64>$<hash_b64>".
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	rand.Read(salt) // never fails
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keyLen)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return fmt.Sprintf("%s$%d$%s$%s", scheme, iterations, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// VerifyPassword reports whether password matches encoded, in constant time
// with respect to the hash. A malformed encoded value never matches.
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != scheme {
		return false
	}
	iters, err := strconv.Atoi(parts[1])
	if err != nil || iters < 1 || iters > maxIterations {
		return false
	}
	salt, err := b64.DecodeString(parts[2])
	if err != nil || len(salt) != saltLen {
		return false
	}
	want, err := b64.DecodeString(parts[3])
	if err != nil || len(want) != keyLen {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iters, keyLen)
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// GenerateSessionToken returns 32 random bytes as unpadded base64url.
func GenerateSessionToken() string {
	b := make([]byte, tokenLen)
	rand.Read(b) // never fails
	return base64.RawURLEncoding.EncodeToString(b)
}

// HashToken returns the SHA-256 hex of token; only this is stored.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type userKey struct{}

// WithUser returns a context carrying the authenticated user.
func WithUser(ctx context.Context, u db.User) context.Context {
	return context.WithValue(ctx, userKey{}, u)
}

// UserFromContext returns the user set by WithUser.
func UserFromContext(ctx context.Context) (db.User, bool) {
	u, ok := ctx.Value(userKey{}).(db.User)
	return u, ok
}
