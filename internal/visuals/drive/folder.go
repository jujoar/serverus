// Package drive lists public Google Drive folders without an account, from the
// page Drive offers for embedding one in a web site.
package drive

import (
	"context"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"serverus/internal/downloader/resolve"
	"serverus/internal/visuals/remote"
)

// Ref names a shared folder. Some old ones also need their resource key.
type Ref struct{ ID, ResourceKey string }

var folderID = regexp.MustCompile(`^[A-Za-z0-9_-]{10,}$`)

// Parse reads the address of a shared folder.
func Parse(raw string) (Ref, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !strings.EqualFold(u.Hostname(), "drive.google.com") {
		return Ref{}, false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if parts[0] == "drive" {
		parts = parts[1:]
	}
	// "u/0" says which account of the visitor, "mobile" which page.
	if len(parts) > 2 && parts[0] == "u" {
		parts = parts[2:]
	}
	if len(parts) > 1 && parts[0] == "mobile" {
		parts = parts[1:]
	}
	ref := Ref{ResourceKey: u.Query().Get("resourcekey")}
	switch {
	case len(parts) == 2 && parts[0] == "folders":
		ref.ID = parts[1]
	case len(parts) == 1 && (parts[0] == "folderview" || parts[0] == "embeddedfolderview"):
		ref.ID = u.Query().Get("id")
	}
	return ref, folderID.MatchString(ref.ID)
}

const maxListing = 16 << 20

var (
	entryStart = regexp.MustCompile(`<div class="flip-entry" id="entry-([A-Za-z0-9_-]+)"`)
	entryLink  = regexp.MustCompile(`href="(https://drive\.google\.com/[^"]*)"`)
	entryTitle = regexp.MustCompile(`<div class="flip-entry-title">([^<]*)</div>`)
)

// Folder is a shared folder. It is a remote.Tree.
type Folder struct {
	ref Ref
	// Files opens one file, answering Drive's virus-scan page where it shows.
	Files *resolve.Client
	Pause time.Duration // between two listings, not to hammer Drive
	last  time.Time
	keys  map[string]string // resource keys, by ID
}

// New returns the folder of ref, listed and downloaded through files.
func New(ref Ref, files *resolve.Client) *Folder {
	return &Folder{ref: ref, Files: files, Pause: 150 * time.Millisecond, keys: map[string]string{ref.ID: ref.ResourceKey}}
}

// Root is the shared folder. Drive's listing does not name it.
func (f *Folder) Root() remote.Node { return remote.Node{ID: f.ref.ID, Dir: true, Size: -1} }

// Local is false: every folder is a request.
func (f *Folder) Local() bool { return false }

// List asks Drive for the entries of one folder. Google's own documents in it
// are left out.
func (f *Folder) List(ctx context.Context, dir remote.Node) ([]remote.Node, error) {
	page, err := f.page(ctx, dir.ID)
	if err != nil {
		return nil, err
	}
	var nodes []remote.Node
	starts := entryStart.FindAllStringSubmatchIndex(page, -1)
	for i, at := range starts {
		end := len(page)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		block := page[at[0]:end]
		link, title := entryLink.FindStringSubmatch(block), entryTitle.FindStringSubmatch(block)
		if link == nil || title == nil {
			continue
		}
		u, err := url.Parse(html.UnescapeString(link[1]))
		if err != nil {
			continue
		}
		node := remote.Node{ID: page[at[2]:at[3]], Name: html.UnescapeString(title[1]), Size: -1}
		switch {
		case strings.Contains(u.Path, "/folders/"):
			node.Dir = true
		case !strings.HasPrefix(u.Path, "/file/"):
			continue
		}
		f.keys[node.ID] = u.Query().Get("resourcekey")
		nodes = append(nodes, node)
	}
	return nodes, nil
}

func (f *Folder) page(ctx context.Context, id string) (string, error) {
	if wait := f.Pause - time.Since(f.last); wait > 0 {
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	defer func() { f.last = time.Now() }()
	query := url.Values{"id": {id}}
	if key := f.keys[id]; key != "" {
		query.Set("resourcekey", key)
	}
	client := &http.Client{Transport: f.Files.Transport, Timeout: time.Minute,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://drive.google.com/embeddedfolderview?"+query.Encode(), nil)
	if err != nil {
		return "", err
	}
	res, err := client.Do(req)
	if err != nil {
		return "", errors.Join(remote.ErrList, err)
	}
	defer res.Body.Close()
	switch {
	// A folder that is not public sends the visitor to sign in.
	case res.StatusCode == http.StatusNotFound || res.StatusCode >= 300 && res.StatusCode < 400:
		return "", remote.ErrGone
	case res.StatusCode != http.StatusOK:
		return "", errors.Join(remote.ErrList, errors.New(res.Status))
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxListing+1))
	switch {
	case err != nil:
		return "", errors.Join(remote.ErrList, err)
	case len(data) > maxListing:
		return "", remote.ErrTooLarge
	case !strings.Contains(string(data), "flip-"): // not that page at all
		return "", remote.ErrList
	}
	return string(data), nil
}

// Open streams one file of the folder.
func (f *Folder) Open(ctx context.Context, file remote.Node) (io.ReadCloser, int64, error) {
	link := "https://drive.google.com/file/d/" + url.PathEscape(file.ID) + "/view"
	if key := f.keys[file.ID]; key != "" {
		link += "?resourcekey=" + url.QueryEscape(key)
	}
	opened, err := f.Files.Open(ctx, link)
	if err != nil {
		return nil, 0, err
	}
	return opened.Body, opened.Size, nil
}
