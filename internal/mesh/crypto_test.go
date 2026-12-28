package mesh

import (
	"bytes"
	"errors"
	"testing"
)

func TestPayloadEncryption(t *testing.T) {
	key, _ := DecodeKey(NewNetworkKey())
	other, _ := DecodeKey(NewNetworkKey())
	plain, aad := []byte(`{"password_hash":"secret"}`), StateAAD("net", "node", "nonce")

	sealed, err := EncryptPayload(key, plain, aad)
	if err != nil || bytes.Contains(sealed, []byte("secret")) {
		t.Fatalf("seal: %q %v", sealed, err)
	}
	if got, err := DecryptPayload(key, sealed, aad); err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("open: %q %v", got, err)
	}
	if again, _ := EncryptPayload(key, plain, aad); bytes.Equal(again, sealed) {
		t.Error("nonce reused")
	}

	tampered := bytes.Clone(sealed)
	tampered[len(tampered)-1] ^= 1
	for name, tt := range map[string]struct{ key, data, aad []byte }{
		"wrong key": {other, sealed, aad},
		"tampered":  {key, tampered, aad},
		"aad":       {key, sealed, StateAAD("net", "node", "other")},
		"truncated": {key, sealed[:5], aad},
	} {
		if _, err := DecryptPayload(tt.key, tt.data, tt.aad); !errors.Is(err, ErrDecrypt) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if _, err := EncryptPayload(key[:16], plain, aad); err == nil {
		t.Error("short key accepted")
	}
}
