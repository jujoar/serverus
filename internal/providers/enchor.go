package providers

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"serverus/internal/diskspace"
	"serverus/internal/sngmeta"
)

// EnchorProvider searches and downloads Clone Hero charts from enchor.us.
type EnchorProvider struct {
	SearchBaseURL string
	FilesBaseURL  string
	Client        *http.Client
	// CheckSpace guards the destination drive; nil skips the pre-flight check.
	CheckSpace func(path string, requiredBytes uint64) error
	saveMu     sync.Mutex // makes "pick a free name, then rename" one step
}

// NewEnchorProvider returns a provider pointed at the live service.
func NewEnchorProvider() *EnchorProvider {
	return &EnchorProvider{
		SearchBaseURL: "https://api.enchor.us",
		FilesBaseURL:  "https://files.enchor.us",
		// Covers the whole body, so it must allow large charts with video.
		Client:     &http.Client{Timeout: 30 * time.Minute},
		CheckSpace: diskspace.CheckSpace,
	}
}

func (*EnchorProvider) GameID() string     { return "clone-hero" }
func (*EnchorProvider) ProviderID() string { return "enchor" }

// Search returns one page (1-based) of results; a blank query returns none.
func (e *EnchorProvider) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	if query = strings.TrimSpace(query); query == "" {
		return nil, nil
	}
	body, err := json.Marshal(map[string]any{
		"search": query, "page": max(page, 1), "per_page": 25, "source": "website",
		"instrument": nil, "difficulty": nil, "drumType": nil,
	})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.SearchBaseURL+"/search", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := e.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("enchor search: %w", err)
	}
	defer res.Body.Close()
	// The live API answers 201 Created.
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("enchor search: %s", res.Status)
	}
	var out struct {
		Data []struct {
			MD5        string `json:"md5"`
			Name       string `json:"name"`
			Artist     string `json:"artist"`
			Album      string `json:"album"`
			Genre      string `json:"genre"`
			Year       string `json:"year"`
			Charter    string `json:"charter"`
			SongLength int    `json:"song_length"`
			HasVideo   bool   `json:"hasVideoBackground"`
			NotesData  struct {
				NoteCounts []noteCount `json:"noteCounts"`
			} `json:"notesData"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("enchor search: %w", err)
	}
	results := make([]SearchResult, 0, len(out.Data))
	for _, s := range out.Data {
		results = append(results, SearchResult{
			ProviderID: e.ProviderID(), ProviderSongID: s.MD5,
			Title: sngmeta.StripTags(s.Name), Artist: sngmeta.StripTags(s.Artist), Album: sngmeta.StripTags(s.Album),
			Genre: sngmeta.StripTags(s.Genre), Year: s.Year, Charter: sngmeta.StripTags(s.Charter),
			HasVideo: s.HasVideo, DurationMS: s.SongLength,
			MissingDifficulties: missingDifficulties(s.NotesData.NoteCounts),
		})
	}
	return results, nil
}

// Download saves the .sng for providerSongID (its md5) into destDir. No partial
// file is left behind, and a full drive gives diskspace.ErrInsufficientSpace.
func (e *EnchorProvider) Download(ctx context.Context, providerSongID, destDir string, onProgress ProgressFunc) (path string, err error) {
	// Registered first, so it runs after the temp file has been removed.
	defer func() {
		if diskspace.IsDiskFull(err) && !errors.Is(err, diskspace.ErrInsufficientSpace) {
			err = fmt.Errorf("enchor download: %w while writing to %s, partial file removed: %w",
				diskspace.ErrInsufficientSpace, destDir, err)
		}
	}()
	if raw, err := hex.DecodeString(providerSongID); err != nil || len(raw) != 16 {
		return "", fmt.Errorf("enchor download: invalid song id %q", providerSongID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.FilesBaseURL+"/"+providerSongID+".sng", nil)
	if err != nil {
		return "", err
	}
	res, err := e.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("enchor download: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("enchor download: %s", res.Status)
	}
	if e.CheckSpace != nil {
		// ContentLength is -1 when unknown; then only the safety margin is checked.
		err := e.CheckSpace(destDir, uint64(max(res.ContentLength, 0)))
		if diskspace.IsDiskFull(err) {
			return "", fmt.Errorf("enchor download: %w", err)
		}
		if err != nil {
			slog.Warn("disk space check failed, downloading anyway", "err", err)
		}
	}

	tmp, err := os.CreateTemp(destDir, ".enchor-*.part")
	if err != nil {
		return "", err
	}
	// After a successful rename both calls fail harmlessly.
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	src := io.Reader(res.Body)
	if res.ContentLength > 0 && onProgress != nil {
		src = &progressReader{r: res.Body, total: res.ContentLength, report: onProgress, last: -1}
	}
	// A body shorter than Content-Length surfaces here as ErrUnexpectedEOF.
	if _, err := io.Copy(tmp, src); err != nil {
		return "", fmt.Errorf("enchor download: %w", err)
	}
	meta, err := sngmeta.Read(tmp)
	if err != nil {
		return "", fmt.Errorf("enchor download: not a valid .sng: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}

	e.saveMu.Lock()
	defer e.saveMu.Unlock()
	path = freePath(destDir, songFileName(meta, providerSongID))
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}
