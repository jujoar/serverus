package mesh

import (
	"bytes"
	"crypto/ecdh"
	"regexp"
	"testing"
)

func keyPair(t *testing.T) *ecdh.PrivateKey {
	t.Helper()
	key, err := NewEphemeralKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func secret(t *testing.T, priv, peer *ecdh.PrivateKey) []byte {
	t.Helper()
	s, err := ComputeSharedSecret(priv, peer.PublicKey().Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestVerificationCode(t *testing.T) {
	a, b, mitm := keyPair(t), keyPair(t), keyPair(t)
	ab, ba := secret(t, a, b), secret(t, b, a)
	code := DeriveVerificationCode(ab, "request")
	if len(ab) != 32 || !bytes.Equal(ab, ba) || code != DeriveVerificationCode(ba, "request") {
		t.Fatal("the two sides disagree")
	}
	if !regexp.MustCompile(`^\d{3}-\d{3}$`).MatchString(code) {
		t.Errorf("code = %q", code)
	}
	// With someone in the middle, each side shares a secret with them instead.
	// Two codes collide by chance once in a million; three in a row never.
	same := 0
	for _, id := range []string{"1", "2", "3"} {
		if DeriveVerificationCode(secret(t, a, mitm), id) == DeriveVerificationCode(secret(t, b, mitm), id) {
			same++
		}
	}
	if same == 3 {
		t.Error("a key mismatch gives the same codes")
	}
	if _, err := ComputeSharedSecret(a, []byte("short")); err == nil {
		t.Error("accepted a bad public key")
	}
	if _, err := ComputeSharedSecret(a, make([]byte, 32)); err == nil {
		t.Error("accepted a low-order public key")
	}
}

func TestCommitment(t *testing.T) {
	pub, other := keyPair(t).PublicKey().Bytes(), keyPair(t).PublicKey().Bytes()
	hash, nonce, err := NewCommitment(pub)
	if err != nil || !VerifyCommitment(hash, pub, nonce) {
		t.Fatal("own commitment rejected", err)
	}
	_, otherNonce, err := NewCommitment(pub)
	if err != nil {
		t.Fatal(err)
	}
	joined := append(bytes.Clone(pub), nonce...)
	for name, ok := range map[string]bool{
		"other key":     VerifyCommitment(hash, other, nonce),
		"other nonce":   VerifyCommitment(hash, pub, otherNonce),
		"other split":   VerifyCommitment(hash, joined[:31], joined[31:]),
		"no commitment": VerifyCommitment(nil, pub, nonce),
	} {
		if ok {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestJoinCodeEncryption(t *testing.T) {
	a, b := keyPair(t), keyPair(t)
	sealed, nonce, err := EncryptJoinCode(secret(t, a, b), "request", "svrs1_code")
	if err != nil || len(nonce) != 12 || bytes.Contains(sealed, []byte("svrs1_")) {
		t.Fatal(sealed, nonce, err)
	}
	key := secret(t, b, a)
	got, err := DecryptJoinCode(key, "request", sealed, nonce)
	if err != nil || got != "svrs1_code" {
		t.Fatal(got, err)
	}
	flip := func(in []byte) []byte {
		out := bytes.Clone(in)
		out[0] ^= 1
		return out
	}
	for name, try := range map[string]func() (string, error){
		"ciphertext": func() (string, error) { return DecryptJoinCode(key, "request", flip(sealed), nonce) },
		"nonce":      func() (string, error) { return DecryptJoinCode(key, "request", sealed, flip(nonce)) },
		"no nonce":   func() (string, error) { return DecryptJoinCode(key, "request", sealed, nil) },
		"request id": func() (string, error) { return DecryptJoinCode(key, "other", sealed, nonce) },
		"key":        func() (string, error) { return DecryptJoinCode(flip(key), "request", sealed, nonce) },
	} {
		if _, err := try(); err == nil {
			t.Errorf("tampered %s was accepted", name)
		}
	}
}
