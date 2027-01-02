package resolve

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path"
	"time"
)

var (
	ErrManual    = errors.New("this link has to be downloaded by hand")
	ErrBlocked   = errors.New("the link leads to a local or private address")
	ErrRedirects = errors.New("the link redirects too many times")
	ErrNotAFile  = errors.New("the host gave a web page instead of the file")
)

// MaxHops is how many redirects and confirmations a link may take.
const MaxHops = 8

// Client downloads from direct links.
type Client struct {
	Transport http.RoundTripper
	// Direct says which links to open; nil: IsDirectDownload. A caller that
	// takes other files than charts sets it. Every redirect is judged either way.
	Direct func(raw string) bool
	// Timeout covers a whole download; 0: 30 minutes, negative: no limit, for
	// callers that cancel a stalled transfer themselves.
	Timeout time.Duration
}

// NewClient returns a client that reaches only public addresses.
func NewClient() *Client { return &Client{Transport: transport(public)} }

// File is an open download. The caller closes Body.
type File struct {
	Body io.ReadCloser
	Size int64  // -1 if unknown
	Name string // as the host names it; may be empty
}

// Open follows raw to its file. Every step is judged again, so a shortener that
// leads to a page only a person can use is refused.
func (c *Client) Open(ctx context.Context, raw string) (*File, error) {
	direct := c.Direct
	if direct == nil {
		direct = IsDirectDownload
	}
	u, ok := parse(raw)
	if !ok || !direct(raw) {
		return nil, ErrManual
	}
	jar, err := cookiejar.New(nil) // Google Drive may ask for its cookie back
	if err != nil {
		return nil, err
	}
	// Covers the whole body, so it must allow large charts with video.
	timeout := max(cmp.Or(c.Timeout, 30*time.Minute), 0)
	client := &http.Client{Transport: c.Transport, Jar: jar, Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	confirmed := false
	for range MaxHops + 1 {
		if _, ok := manual(u); ok {
			return nil, ErrManual
		}
		u = prepare(u)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, err
		}
		res, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("download: %w", err)
		}
		switch res.StatusCode {
		case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
			http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
			next, err := res.Location()
			res.Body.Close()
			if err != nil || (next.Scheme != "http" && next.Scheme != "https") {
				return nil, fmt.Errorf("download: bad redirect")
			}
			u = next
			continue
		case http.StatusOK:
		default:
			res.Body.Close()
			return nil, fmt.Errorf("download: %s", res.Status)
		}
		disposition, params, _ := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
		kind, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
		if kind == "text/html" && disposition != "attachment" {
			next, ok := confirmation(u, res.Body)
			res.Body.Close()
			if !ok || confirmed {
				return nil, ErrNotAFile
			}
			u, confirmed = next, true
			continue
		}
		return &File{Body: res.Body, Size: res.ContentLength, Name: fileName(params["filename"], u)}, nil
	}
	return nil, ErrRedirects
}

func fileName(sent string, u *url.URL) string {
	if sent != "" {
		return sent
	}
	if name := path.Base(u.Path); path.Ext(name) != "" {
		return name
	}
	return ""
}
