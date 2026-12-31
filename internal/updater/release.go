package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultEndpoint answers with the newest published release; drafts and
// pre-releases are never it.
const DefaultEndpoint = "https://api.github.com/repos/jujoar/serverus/releases/latest"

const (
	checkTimeout = 20 * time.Second
	maxRelease   = 1 << 20
	maxNotes     = 20_000
	releasePages = "https://github.com/jujoar/serverus/"
)

// Release is what the UI shows of a published release.
type Release struct {
	Version     string    `json:"version"`
	Notes       string    `json:"notes"` // Markdown; show as text only
	URL         string    `json:"url"`
	PublishedAt time.Time `json:"published_at"`
	assets      map[string]asset
}

type asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

// fetch returns the newest release, or nil if there is none. It sends etag, and
// an unchanged answer (304) returns cached.
func (s *Service) fetch(ctx context.Context, cached *Release, etag string) (*Release, string, error) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	req, err := s.request(ctx, s.opts.Endpoint)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if etag != "" && cached != nil {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := s.opts.Client.Do(req)
	if err != nil {
		return nil, "", coded(CodeNetwork, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotModified && cached != nil:
		return cached, etag, nil
	case resp.StatusCode == http.StatusNotFound:
		return nil, "", nil
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		return nil, "", coded(CodeRateLimited, fmt.Errorf("GitHub answered %d", resp.StatusCode))
	case resp.StatusCode != http.StatusOK:
		return nil, "", coded(CodeNetwork, fmt.Errorf("GitHub answered %d", resp.StatusCode))
	}
	var body struct {
		Tag       string    `json:"tag_name"`
		Body      string    `json:"body"`
		URL       string    `json:"html_url"`
		Published time.Time `json:"published_at"`
		Assets    []asset   `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxRelease)).Decode(&body); err != nil {
		return nil, "", coded(CodeBadRelease, fmt.Errorf("read the release: %w", err))
	}
	if _, ok := parseVersion(body.Tag); !ok {
		return nil, "", coded(CodeBadRelease, errors.New("the release has no version tag"))
	}
	release := &Release{Version: strings.TrimPrefix(body.Tag, "v"), Notes: body.Body,
		PublishedAt: body.Published, assets: map[string]asset{}}
	if len(release.Notes) > maxNotes {
		release.Notes = strings.ToValidUTF8(release.Notes[:maxNotes], "")
	}
	if strings.HasPrefix(body.URL, releasePages) { // the UI links to it
		release.URL = body.URL
	}
	for _, a := range body.Assets {
		release.assets[a.Name] = a
	}
	return release, resp.Header.Get("ETag"), nil
}

// request names the program and nothing about the user.
func (s *Service) request(ctx context.Context, url string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err == nil {
		req.Header.Set("User-Agent", "Serverus-Updater/"+s.opts.Current)
	}
	return req, err
}
