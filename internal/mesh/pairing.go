package mesh

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"slices"
)

// Join pairing: both sides of a "request to join" agree on a secret through an
// ephemeral X25519 exchange, compare a short code derived from it, and then the
// Join Code travels sealed under that secret.
//
// The joining side commits to its public key before it sees the other one, and
// reveals it afterwards. Neither side, nor anyone in between, can then search for
// a key that produces a wanted code.

const commitmentNonceSize = 32

func commitment(pub, nonce []byte) []byte {
	sum := sha256.Sum256(slices.Concat(pub, nonce))
	return sum[:]
}

// NewCommitment returns SHA-256(pub || nonce) and the random nonce.
func NewCommitment(pub []byte) (hash, nonce []byte, err error) {
	nonce = make([]byte, commitmentNonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return commitment(pub, nonce), nonce, nil
}

// VerifyCommitment reports whether pub and nonce are what was committed to. The
// lengths are fixed, so that no other split of the same bytes passes.
func VerifyCommitment(hash, pub, nonce []byte) bool {
	return len(pub) == 32 && len(nonce) == commitmentNonceSize &&
		subtle.ConstantTimeCompare(hash, commitment(pub, nonce)) == 1
}

// CancelToken lets only the two sides of a pairing withdraw it.
func CancelToken(sharedSecret []byte, requestID string) string {
	sum := pairingHash("serverus-join-cancel-v1:", sharedSecret, requestID)
	return hex.EncodeToString(sum[:])
}

// NewEphemeralKeyPair returns a one-time X25519 private key.
func NewEphemeralKeyPair() (*ecdh.PrivateKey, error) {
	return ecdh.X25519().GenerateKey(rand.Reader)
}

// ComputeSharedSecret returns the 32-byte secret of priv and the peer's public key.
func ComputeSharedSecret(priv *ecdh.PrivateKey, peerPubBytes []byte) ([]byte, error) {
	pub, err := ecdh.X25519().NewPublicKey(peerPubBytes)
	if err != nil {
		return nil, fmt.Errorf("peer public key: %w", err)
	}
	return priv.ECDH(pub)
}

// pairingHash binds a secret and a request ID to one purpose.
func pairingHash(label string, sharedSecret []byte, requestID string) [sha256.Size]byte {
	return sha256.Sum256(slices.Concat([]byte(label), sharedSecret, []byte(requestID)))
}

// DeriveVerificationCode returns the XXX-XXX code that people compare on both screens.
func DeriveVerificationCode(sharedSecret []byte, requestID string) string {
	sum := pairingHash("serverus-join-sas-v1:", sharedSecret, requestID)
	n := binary.BigEndian.Uint64(sum[:8]) % 1_000_000
	return fmt.Sprintf("%03d-%03d", n/1000, n%1000)
}

func pairingCipher(sharedSecret []byte, requestID string) (cipher.AEAD, error) {
	key := pairingHash("serverus-join-enc-v1:", sharedSecret, requestID)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// EncryptJoinCode seals a Join Code for the holder of sharedSecret.
func EncryptJoinCode(sharedSecret []byte, requestID, joinCode string) (ciphertext, nonce []byte, err error) {
	gcm, err := pairingCipher(sharedSecret, requestID)
	if err != nil {
		return nil, nil, err
	}
	nonce = make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return gcm.Seal(nil, nonce, []byte(joinCode), []byte(requestID)), nonce, nil
}

// DecryptJoinCode reverses EncryptJoinCode.
func DecryptJoinCode(sharedSecret []byte, requestID string, ciphertext, nonce []byte) (string, error) {
	gcm, err := pairingCipher(sharedSecret, requestID)
	if err != nil {
		return "", err
	}
	if len(nonce) != gcm.NonceSize() {
		return "", ErrDecrypt
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, []byte(requestID))
	if err != nil {
		return "", ErrDecrypt
	}
	return string(plain), nil
}
