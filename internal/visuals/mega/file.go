package mega

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// File is an open download. Body is already decrypted.
type File struct {
	Body io.ReadCloser
	Name string
	Size int64
}

type grant struct {
	Size       int64  `json:"s"`
	Attributes string `json:"at"`
	URL        string `json:"g"`
}

// storage reports whether a download address is one of MEGA's own.
func storage(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return strings.HasSuffix(host, ".mega.co.nz") || strings.HasSuffix(host, ".mega.nz")
}

// Open streams the file of a file link, or the one file a folder link points to.
func (c *Client) Open(ctx context.Context, link Link) (*File, error) {
	if link.Folder {
		tree, err := c.Folder(ctx, link)
		if err != nil {
			return nil, err
		}
		return tree.openNode(ctx, link.File)
	}
	var g grant
	if err := c.call(ctx, "", map[string]any{"a": "g", "g": 1, "ssl": 2, "p": link.ID}, &g); err != nil {
		return nil, err
	}
	aesKey, _ := fileKeys(link.Key)
	name, err := attributeName(aesKey, g.Attributes)
	if err != nil {
		return nil, err
	}
	body, err := c.stream(ctx, g, link.Key)
	if err != nil {
		return nil, err
	}
	return &File{Body: body, Name: name, Size: g.Size}, nil
}

// stream downloads what a grant allows and decrypts it as it arrives.
func (c *Client) stream(ctx context.Context, g grant, key []byte) (io.ReadCloser, error) {
	if g.Size < 0 || !storage(g.URL) {
		return nil, ErrAPI
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.URL, nil)
	if err != nil {
		return nil, err
	}
	res, err := c.http().Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAPI, err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		if res.StatusCode == quotaStatus {
			return nil, ErrQuota
		}
		return nil, fmt.Errorf("%w: %s", ErrAPI, res.Status)
	}
	body, err := newDecrypted(res.Body, key, g.Size)
	if err != nil {
		res.Body.Close()
	}
	return body, err
}
