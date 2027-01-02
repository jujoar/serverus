package mega

import (
	"context"
	"io"
	"strings"

	"serverus/internal/visuals/remote"
)

// Folder is a shared folder, listed whole at once. It is a remote.Tree.
type Folder struct {
	client   *Client
	shared   string // handle of the link
	root     remote.Node
	children map[string][]remote.Node // by the handle of their folder
	keys     map[string][]byte        // of the files
	names    map[string]string
}

type node struct {
	Handle     string `json:"h"`
	Parent     string `json:"p"`
	Type       int    `json:"t"` // 0 a file, 1 a folder
	Attributes string `json:"a"`
	Key        string `json:"k"` // "owner:key", several separated by "/"
	Size       int64  `json:"s"`
}

// Folder lists a folder link. Names and keys are decrypted; what cannot be is
// left out.
func (c *Client) Folder(ctx context.Context, link Link) (*Folder, error) {
	var answer struct {
		Nodes []node `json:"f"`
	}
	if err := c.call(ctx, link.ID, map[string]any{"a": "f", "c": 1, "r": 1, "ca": 1}, &answer); err != nil {
		return nil, err
	}
	f := &Folder{client: c, shared: link.ID, children: map[string][]remote.Node{},
		keys: map[string][]byte{}, names: map[string]string{}}
	known := map[string]bool{}
	for _, n := range answer.Nodes {
		known[n.Handle] = true
	}
	dirs := map[string]remote.Node{}
	for _, n := range answer.Nodes {
		key, ok := nodeKey(link.Key, n.Key)
		if !ok || (n.Type != 0 && n.Type != 1) {
			continue
		}
		aesKey := key
		if len(key) == fileKeyLen {
			aesKey, _ = fileKeys(key)
		}
		name, err := attributeName(aesKey, n.Attributes)
		if err != nil || (n.Type == 0) != (len(key) == fileKeyLen) {
			continue
		}
		entry := remote.Node{ID: n.Handle, Name: name, Dir: n.Type == 1, Size: n.Size}
		if entry.Dir {
			dirs[n.Handle] = entry
		} else {
			f.keys[n.Handle] = key
		}
		f.names[n.Handle] = name
		if !known[n.Parent] {
			f.root = entry // the folder that was shared
			continue
		}
		f.children[n.Parent] = append(f.children[n.Parent], entry)
	}
	if link.Sub != "" {
		f.root = dirs[link.Sub]
	}
	if f.root.ID == "" {
		if len(answer.Nodes) > 0 && len(f.names) == 0 {
			return nil, ErrKey
		}
		return nil, remote.ErrGone
	}
	return f, nil
}

// nodeKey finds the part of a node's key field that the folder key opens.
func nodeKey(folderKey []byte, field string) ([]byte, bool) {
	for _, part := range strings.Split(field, "/") {
		_, encoded, ok := strings.Cut(part, ":")
		if !ok {
			continue
		}
		if data, err := decode(encoded); err == nil {
			return decryptKey(folderKey, data)
		}
	}
	return nil, false
}

// Root is the folder that was shared, or the one inside it the link names.
func (f *Folder) Root() remote.Node { return f.root }

// List returns what a folder holds.
func (f *Folder) List(_ context.Context, dir remote.Node) ([]remote.Node, error) {
	return append([]remote.Node(nil), f.children[dir.ID]...), nil
}

// Local is true: the whole folder was listed at once.
func (f *Folder) Local() bool { return true }

// Open streams a file of the folder, decrypted.
func (f *Folder) Open(ctx context.Context, file remote.Node) (io.ReadCloser, int64, error) {
	opened, err := f.openNode(ctx, file.ID)
	if err != nil {
		return nil, 0, err
	}
	return opened.Body, opened.Size, nil
}

func (f *Folder) openNode(ctx context.Context, handle string) (*File, error) {
	key, ok := f.keys[handle]
	if !ok {
		return nil, remote.ErrGone
	}
	var g grant
	if err := f.client.call(ctx, f.shared, map[string]any{"a": "g", "g": 1, "ssl": 2, "n": handle}, &g); err != nil {
		return nil, err
	}
	body, err := f.client.stream(ctx, g, key)
	if err != nil {
		return nil, err
	}
	return &File{Body: body, Name: f.names[handle], Size: g.Size}, nil
}
