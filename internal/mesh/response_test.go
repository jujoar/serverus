package mesh

import (
	"errors"
	"net/http"
	"testing"
)

func TestSignResponse(t *testing.T) {
	key := make([]byte, KeySize)
	body := []byte(`{"songs":[]}`)
	h := http.Header{}
	SignResponse(h, 200, "nonce", "node-a", key, body)

	if id, err := VerifyResponse(h, 200, "nonce", key, body); err != nil || id != "node-a" {
		t.Fatalf("valid response: id=%q err=%v", id, err)
	}
	other := make([]byte, KeySize)
	other[0] = 1
	forged := h.Clone()
	forged.Set(HeaderNode, "node-b")
	for name, verify := range map[string]func() (string, error){
		"body":   func() (string, error) { return VerifyResponse(h, 200, "nonce", key, []byte(`{}`)) },
		"status": func() (string, error) { return VerifyResponse(h, 201, "nonce", key, body) },
		"replay": func() (string, error) { return VerifyResponse(h, 200, "other", key, body) },
		"key":    func() (string, error) { return VerifyResponse(h, 200, "nonce", other, body) },
		"node":   func() (string, error) { return VerifyResponse(forged, 200, "nonce", key, body) },
	} {
		if _, err := verify(); !errors.Is(err, ErrBadSignature) {
			t.Errorf("tampered %s: err=%v", name, err)
		}
	}
	if _, err := VerifyResponse(http.Header{}, 200, "nonce", key, body); !errors.Is(err, ErrMissingHeader) {
		t.Errorf("unsigned: err=%v", err)
	}
}
