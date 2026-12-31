package providers

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

// A RhythmVerse file cannot be looked up by its ID, so the ID carries the link.
// It is signed: a user's request must not be able to name any URL for an admin
// to download. Nodes of one network share the secret, and it outlives restarts.

// SetSecret sets the network's key. Empty makes a random one, so that IDs last
// only until Serverus stops.
func (p *RhythmVerseProvider) SetSecret(secret string) {
	key := []byte(secret)
	if secret == "" {
		key = []byte(rand.Text())
	}
	// A key of its own, apart from the one that signs peer requests.
	derived := mac(key, "serverus rhythmverse song id")
	p.secret.Store(&derived)
}

func mac(key []byte, message string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))
	return h.Sum(nil)
}

const idMacSize = 16

var idText = base64.RawURLEncoding

// seal makes the song ID of a file.
func (p *RhythmVerseProvider) seal(fileID, link string, direct bool) string {
	flag := "0"
	if direct {
		flag = "1"
	}
	payload := fileID + "\n" + flag + "\n" + link
	return idText.EncodeToString([]byte(payload)) + "." + idText.EncodeToString(mac(*p.secret.Load(), payload)[:idMacSize])
}

// open reads a song ID back, or returns ErrStaleSong.
func (p *RhythmVerseProvider) open(id string) (link string, direct bool, err error) {
	body, sum, _ := strings.Cut(id, ".")
	payload, errBody := idText.DecodeString(body)
	given, errSum := idText.DecodeString(sum)
	if errBody != nil || errSum != nil || !hmac.Equal(given, mac(*p.secret.Load(), string(payload))[:idMacSize]) {
		return "", false, ErrStaleSong
	}
	parts := strings.SplitN(string(payload), "\n", 3)
	if len(parts) != 3 {
		return "", false, ErrStaleSong
	}
	return parts[2], parts[1] == "1", nil
}
