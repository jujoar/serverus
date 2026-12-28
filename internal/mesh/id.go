// Package mesh implements node identity, Join Codes and peer request signing.
package mesh

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// KeySize is the length of a network key in bytes.
const KeySize = 32

// NewUUID returns a random RFC 4122 version 4 UUID.
func NewUUID() string {
	var b [16]byte
	rand.Read(b[:])         // never fails since Go 1.24
	b[6] = b[6]&0x0f | 0x40 // version 4
	b[8] = b[8]&0x3f | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// NewNetworkKey returns a new random network key, base64url encoded.
func NewNetworkKey() string {
	b := make([]byte, KeySize)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// DecodeKey decodes a network key and checks its length. Its errors never
// contain the key.
func DecodeKey(key string) ([]byte, error) {
	b, err := base64.RawURLEncoding.DecodeString(key)
	if err != nil || len(b) != KeySize {
		return nil, fmt.Errorf("network key must be %d base64url-encoded bytes", KeySize)
	}
	return b, nil
}
