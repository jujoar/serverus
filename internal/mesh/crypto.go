package mesh

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
)

// Marks a response body as encrypted.
const (
	HeaderEncrypted = "X-Serverus-Encrypted"
	CipherAES256GCM = "aes-256-gcm"
)

// ErrDecrypt means a payload is damaged, or was sealed with another key or context.
var ErrDecrypt = errors.New("cannot decrypt payload")

// StateAAD binds an encrypted state to the network, the responder and the request.
func StateAAD(networkID, responderNodeID, requestNonce string) []byte {
	return []byte(networkID + "\n" + responderNodeID + "\n" + requestNonce)
}

// stateCipher uses a subkey of the network key, which itself only ever signs.
func stateCipher(networkKey []byte) (cipher.AEAD, error) {
	if len(networkKey) != KeySize {
		return nil, errors.New("invalid network key size")
	}
	subkey := sha256.Sum256(append([]byte("serverus-mesh-enc-v1:"), networkKey...))
	block, err := aes.NewCipher(subkey[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// EncryptPayload returns a random nonce followed by the sealed plaintext.
func EncryptPayload(networkKey, plaintext, aad []byte) ([]byte, error) {
	gcm, err := stateCipher(networkKey)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize(), gcm.NonceSize()+len(plaintext)+gcm.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, aad), nil
}

// DecryptPayload reverses EncryptPayload.
func DecryptPayload(networkKey, payload, aad []byte) ([]byte, error) {
	gcm, err := stateCipher(networkKey)
	if err != nil {
		return nil, err
	}
	if len(payload) < gcm.NonceSize() {
		return nil, ErrDecrypt
	}
	plain, err := gcm.Open(nil, payload[:gcm.NonceSize()], payload[gcm.NonceSize():], aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	return plain, nil
}
