package providers

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"serverus/internal/diskspace"
	"serverus/internal/downloader/archive"
	"serverus/internal/downloader/resolve"
	"serverus/internal/version"
)

// RhythmVerse publishes no API. These are the requests its own pages make, so
// they may change without notice. Only what a person searches for is asked, one
// page at a time: nothing is crawled or kept.
const (
	RhythmVerseID = "rhythmverse"
	rvSearchPath  = "/api/all/songfiles/search/live"
	rvPerPage     = 25
	rvMinText     = 3 // it refuses a shorter search
)

// The sort_by values of RhythmVerse for those of a SearchQuery.
var rvSorts = map[string]string{"title": "title", "artist": "artist", "length": "length", "modified": "update_date"}

// RhythmVerseProvider searches and downloads the charts of rhythmverse.co.
type RhythmVerseProvider struct {
	BaseURL string
	Client  *http.Client
	Files   *resolve.Client // fetches the charts from whichever host has them
	Timeout time.Duration   // of one search
	Spacing time.Duration   // least time between the starts of two searches

	mu     sync.Mutex
	next   time.Time
	secret atomic.Pointer[[]byte] // signs song IDs; see SetSecret
}

// NewRhythmVerseProvider returns a provider pointed at the live site.
func NewRhythmVerseProvider() *RhythmVerseProvider {
	p := &RhythmVerseProvider{
		BaseURL: "https://rhythmverse.co", Client: &http.Client{}, Files: resolve.NewClient(),
		Timeout: 10 * time.Second, Spacing: 500 * time.Millisecond,
	}
	p.SetSecret("")
	return p
}

func (*RhythmVerseProvider) GameID() string     { return "clone-hero" }
func (*RhythmVerseProvider) ProviderID() string { return RhythmVerseID }

// pace waits for this search's turn.
func (p *RhythmVerseProvider) pace(ctx context.Context) error {
	p.mu.Lock()
	at := p.next
	if now := time.Now(); at.Before(now) {
		at = now
	}
	p.next = at.Add(p.Spacing)
	p.mu.Unlock()
	select {
	case <-time.After(time.Until(at)):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// rvText is what to search for: the keyword, or else a name from the filters.
func rvText(q SearchQuery) string {
	for _, s := range []string{q.Keyword, q.Title.Value, q.Artist.Value, q.Album.Value, q.Charter.Value} {
		if utf8.RuneCountInString(s) >= rvMinText {
			return s
		}
	}
	return ""
}

// Search returns one page. It has no filters, so they are applied to that page
// here: it may hold fewer results than there are, or none with more to come.
func (p *RhythmVerseProvider) Search(ctx context.Context, q SearchQuery) (SearchPage, error) {
	if q = q.Trimmed(); q.Empty() {
		return SearchPage{}, nil
	}
	if q.Drums != "" || slices.ContainsFunc(q.Features, func(f string) bool { return f != "vocals" }) {
		return SearchPage{}, ErrUnsupportedFilters
	}
	text := rvText(q)
	if text == "" {
		return SearchPage{}, ErrNeedsKeyword
	}
	page := max(q.Page, 1)
	form := url.Values{"data_type": {"full"}, "text": {text}, "page": {strconv.Itoa(page)}, "records": {strconv.Itoa(rvPerPage)}}
	if by := rvSorts[q.Sort]; by != "" {
		form.Set("sort[0][sort_by]", by)
		form.Set("sort[0][sort_order]", "ASC")
		if q.Descending {
			form.Set("sort[0][sort_order]", "DESC")
		}
	}
	reply, err := p.post(ctx, form)
	if err != nil {
		return SearchPage{}, err
	}
	songs := reply.Data.Songs
	out := SearchPage{
		Results: make([]SearchResult, 0, len(songs)),
		HasMore: len(songs) > 0 && page*rvPerPage < reply.Data.Records.value.TotalFiltered.n,
	}
	for _, s := range songs {
		if r, ok := p.result(s); ok && matches(q, text, r) {
			out.Results = append(out.Results, r)
		}
	}
	return out, nil
}

func (p *RhythmVerseProvider) post(ctx context.Context, form url.Values) (rvReply, error) {
	var reply rvReply
	if err := p.pace(ctx); err != nil {
		return reply, rvError(err)
	}
	ctx, cancel := context.WithTimeout(ctx, p.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL+rvSearchPath, strings.NewReader(form.Encode()))
	if err != nil {
		return reply, rvError(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Serverus/"+version.Current)
	res, err := p.Client.Do(req)
	if err != nil {
		return reply, rvError(err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusTooManyRequests:
		return reply, rvError(fmt.Errorf("%w: %s", ErrSearchBusy, res.Status))
	default:
		return reply, rvError(errors.New(res.Status))
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(&reply); err != nil {
		return reply, rvError(err)
	}
	if reply.Status != "success" {
		return reply, rvError(fmt.Errorf("status %q: %s", reply.Status, cmp.Or(reply.Error.value.Message, "no reason given")))
	}
	return reply, nil
}

func rvError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("rhythmverse search: %w: %w", ErrSearchTimeout, err)
	}
	return fmt.Errorf("rhythmverse search: %w", err)
}

// Download fetches the chart that providerSongID names and unpacks it into
// destDir, leaving nothing behind if it is not a chart.
func (p *RhythmVerseProvider) Download(ctx context.Context, providerSongID, destDir string, onProgress ProgressFunc) (string, error) {
	link, direct, err := p.open(providerSongID)
	if err != nil {
		return "", fmt.Errorf("rhythmverse download: %w", err)
	}
	if !direct {
		return "", fmt.Errorf("rhythmverse download: %w: %s", ErrManualDownload, link)
	}
	path, err := archive.FromURL(ctx, p.Files, link, destDir, onProgress)
	if diskspace.IsDiskFull(err) && !errors.Is(err, diskspace.ErrInsufficientSpace) {
		err = fmt.Errorf("%w: %w", diskspace.ErrInsufficientSpace, err)
	}
	if err != nil {
		return "", fmt.Errorf("rhythmverse download: %w", err)
	}
	return path, nil
}

// Check tells whether providerSongID can be downloaded.
func (p *RhythmVerseProvider) Check(providerSongID string) error {
	_, direct, err := p.open(providerSongID)
	if err == nil && !direct {
		return ErrManualDownload
	}
	return err
}
