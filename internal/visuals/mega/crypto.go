package mega

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"io"
)

// ErrKey means a link whose key does not open what it points to.
var ErrKey = errors.New("the MEGA link's key is wrong")

// fileKeys splits the 256-bit key of a file into its AES key (the two halves
// folded together) and the first counter block of its content.
func fileKeys(key []byte) (aesKey, counter []byte) {
	aesKey, counter = make([]byte, 16), make([]byte, 16)
	for i := range aesKey {
		aesKey[i] = key[i] ^ key[i+16]
	}
	copy(counter, key[16:24])
	return aesKey, counter
}

// decryptKey opens the key of a node of a folder, which is encrypted block by
// block (ECB) with the folder's key.
func decryptKey(folderKey, encrypted []byte) ([]byte, bool) {
	block, err := aes.NewCipher(folderKey)
	if err != nil || (len(encrypted) != fileKeyLen && len(encrypted) != folderKeyLen) {
		return nil, false
	}
	out := make([]byte, len(encrypted))
	for i := 0; i < len(encrypted); i += aes.BlockSize {
		block.Decrypt(out[i:i+aes.BlockSize], encrypted[i:i+aes.BlockSize])
	}
	return out, true
}

// attributeName reads the name out of a node's attributes: AES-CBC with a zero
// IV over "MEGA{...}", padded with zeros.
func attributeName(aesKey []byte, attributes string) (string, error) {
	data, err := decode(attributes)
	if err != nil || len(data) == 0 || len(data)%aes.BlockSize != 0 {
		return "", ErrKey
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", ErrKey
	}
	cipher.NewCBCDecrypter(block, make([]byte, aes.BlockSize)).CryptBlocks(data, data)
	body, ok := bytes.CutPrefix(data, []byte("MEGA"))
	if !ok {
		return "", ErrKey
	}
	var parsed struct {
		Name string `json:"n"`
	}
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&parsed); err != nil {
		return "", ErrKey
	}
	return parsed.Name, nil
}

// decrypted streams the content of a file, which is AES-CTR. It fails if the
// body ends before size bytes.
type decrypted struct {
	body   io.ReadCloser
	stream cipher.Stream
	left   int64
}

func newDecrypted(body io.ReadCloser, key []byte, size int64) (io.ReadCloser, error) {
	aesKey, counter := fileKeys(key)
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, ErrKey
	}
	return &decrypted{body: body, stream: cipher.NewCTR(block, counter), left: size}, nil
}

func (d *decrypted) Read(b []byte) (int, error) {
	n, err := d.body.Read(b)
	d.stream.XORKeyStream(b[:n], b[:n])
	d.left -= int64(n)
	switch {
	case d.left < 0:
		return n, io.ErrUnexpectedEOF
	case errors.Is(err, io.EOF) && d.left > 0:
		return n, io.ErrUnexpectedEOF
	}
	return n, err
}

func (d *decrypted) Close() error { return d.body.Close() }
