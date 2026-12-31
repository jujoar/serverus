package providers

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"serverus/internal/diskspace"
	"serverus/internal/sng"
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
	layoutMu   sync.Mutex
	layouts    map[string]*sng.Package // of the songs previewed, by URL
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
	if onProgress != nil {
		src = &progressReader{r: res.Body, total: res.ContentLength, report: onProgress}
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
