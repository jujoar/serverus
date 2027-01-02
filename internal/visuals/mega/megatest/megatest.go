// Package megatest is a MEGA of made-up files for tests: it encrypts them as
// MEGA does and serves its API and its storage. Nothing reaches the network.
package megatest

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

// Node is a file or a folder of a shared folder.
type Node struct {
	Handle, Parent, Name string
	Content              []byte // nil for a folder
}

type file struct {
	name    string
	key     []byte // 32 bytes
	content []byte
}

// Fake is the server. Set Quota to answer downloads with the transfer limit.
type Fake struct {
	mu      sync.Mutex
	files   map[string]file
	folders map[string][]map[string]any
	Quota   bool
	// Downloaded are the handles whose content was asked for.
	Downloaded []string
	// Code, if not 0, answers every API call.
	Code int
}

// New returns an empty MEGA.
func New() *Fake { return &Fake{files: map[string]file{}, folders: map[string][]map[string]any{}} }

func encode(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// keyOf makes up the key of a handle.
func keyOf(handle string, size int) []byte {
	sum := sha256.Sum256([]byte("key of " + handle))
	return sum[:size]
}

func folded(key []byte) []byte {
	if len(key) == 16 {
		return key
	}
	out := make([]byte, 16)
	for i := range out {
		out[i] = key[i] ^ key[i+16]
	}
	return out
}

func attributes(key []byte, name string) string {
	body, _ := json.Marshal(map[string]string{"n": name})
	data := append([]byte("MEGA"), body...)
	data = append(data, make([]byte, (16-len(data)%16)%16)...)
	block, _ := aes.NewCipher(folded(key))
	cipher.NewCBCEncrypter(block, make([]byte, 16)).CryptBlocks(data, data)
	return encode(data)
}

// Encrypt is the content of a file as MEGA stores it.
func Encrypt(key, content []byte) []byte {
	counter := make([]byte, 16)
	copy(counter, key[16:24])
	block, _ := aes.NewCipher(folded(key))
	out := make([]byte, len(content))
	cipher.NewCTR(block, counter).XORKeyStream(out, content)
	return out
}

// AddFile shares one file and returns its link.
func (f *Fake) AddFile(id, name string, content []byte) string {
	key := keyOf(id, 32)
	f.files[id] = file{name, key, content}
	return "https://mega.nz/file/" + id + "#" + encode(key)
}

// AddFolder shares a folder, whose handle is id, and returns its link. Nodes
// without a parent are in it.
func (f *Fake) AddFolder(id, name string, nodes []Node) string {
	folderKey := keyOf(id, 16)
	list := []map[string]any{{"h": id, "p": "", "t": 1, "a": attributes(folderKey, name), "k": id + ":" + encrypted(folderKey, folderKey)}}
	for _, n := range nodes {
		size, kind := 16, 1
		if n.Content != nil {
			size, kind = 32, 0
		}
		key := keyOf(n.Handle, size)
		if n.Content != nil {
			f.files[n.Handle] = file{n.Name, key, n.Content}
		}
		parent := n.Parent
		if parent == "" {
			parent = id
		}
		list = append(list, map[string]any{"h": n.Handle, "p": parent, "t": kind, "a": attributes(key, n.Name),
			"k": id + ":" + encrypted(folderKey, key), "s": len(n.Content)})
	}
	f.folders[id] = list
	return "https://mega.nz/folder/" + id + "#" + encode(folderKey)
}

func encrypted(folderKey, key []byte) string {
	block, _ := aes.NewCipher(folderKey)
	out := make([]byte, len(key))
	for i := 0; i < len(key); i += 16 {
		block.Encrypt(out[i:i+16], key[i:i+16])
	}
	return encode(out)
}

// ServeHTTP answers the API at /cs and the storage at /dl/{handle}.
func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if handle, ok := strings.CutPrefix(r.URL.Path, "/dl/"); ok {
		if f.Quota {
			w.WriteHeader(509)
			return
		}
		f.Downloaded = append(f.Downloaded, handle)
		w.Write(Encrypt(f.files[handle].key, f.files[handle].content))
		return
	}
	var commands []map[string]any
	if json.NewDecoder(r.Body).Decode(&commands) != nil || len(commands) != 1 {
		w.Write([]byte("-2"))
		return
	}
	if f.Code != 0 {
		json.NewEncoder(w).Encode(f.Code)
		return
	}
	command := commands[0]
	if command["a"] == "f" {
		nodes, ok := f.folders[r.URL.Query().Get("n")]
		if !ok {
			w.Write([]byte("[-9]"))
			return
		}
		json.NewEncoder(w).Encode([]any{map[string]any{"f": nodes}})
		return
	}
	handle, _ := command["p"].(string)
	if handle == "" {
		handle, _ = command["n"].(string)
	}
	found, ok := f.files[handle]
	if !ok {
		w.Write([]byte("[-9]"))
		return
	}
	json.NewEncoder(w).Encode([]any{map[string]any{"s": len(found.content), "at": attributes(found.key, found.name),
		"g": "https://gfs270n1.userstorage.mega.co.nz/dl/" + handle}})
}
