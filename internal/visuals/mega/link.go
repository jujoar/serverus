// Package mega downloads public MEGA links. MEGA stores everything encrypted
// and puts the key in the link, after "#", which no server is ever sent: files,
// names and folder listings are decrypted here.
package mega

import (
	"encoding/base64"
	"net/url"
	"regexp"
	"strings"
)

// Lengths of the keys in links.
const (
	fileKeyLen   = 32
	folderKeyLen = 16
)

// Link is a public MEGA link.
type Link struct {
	Folder bool
	ID     string
	Key    []byte
	Sub    string // a folder inside the shared one
	File   string // one file inside the shared folder
}

var handle = regexp.MustCompile(`^[A-Za-z0-9_-]{6,16}$`)

func decode(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(strings.NewReplacer("+", "-", "/", "_", ",", "").Replace(s), "="))
}

// Parse reads a file or folder link, in the present form ("/file/id#key") or
// the former one ("/#!id!key"). A link without its key is none.
func Parse(raw string) (Link, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return Link{}, false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if host != "mega.nz" && host != "mega.co.nz" {
		return Link{}, false
	}
	var link Link
	var key string
	path := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case len(path) == 2 && (path[0] == "file" || path[0] == "folder"):
		var rest string
		key, rest, _ = strings.Cut(u.Fragment, "/")
		link.Folder, link.ID = path[0] == "folder", path[1]
		if kind, id, ok := strings.Cut(rest, "/"); ok && link.Folder && handle.MatchString(id) {
			switch kind {
			case "folder":
				link.Sub = id
			case "file":
				link.File = id
			}
		}
	default:
		parts := strings.Split(u.Fragment, "!")
		if len(parts) < 3 || (parts[0] != "" && parts[0] != "F") {
			return Link{}, false
		}
		link.Folder, link.ID, key = parts[0] == "F", parts[1], parts[2]
		if len(parts) > 3 && link.Folder && handle.MatchString(parts[3]) {
			link.Sub = parts[3]
		}
	}
	want := fileKeyLen
	if link.Folder {
		want = folderKeyLen
	}
	link.Key, err = decode(key)
	return link, err == nil && len(link.Key) == want && handle.MatchString(link.ID)
}
