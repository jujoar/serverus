package providers

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// EnchorProvider searches and downloads Clone Hero charts from enchor.us.
type EnchorProvider struct {
	SearchBaseURL string
	FilesBaseURL  string
	Client        *http.Client
	saveMu        sync.Mutex // makes "pick a free name, then rename" one step
}

// NewEnchorProvider returns a provider pointed at the live service.
func NewEnchorProvider() *EnchorProvider {
	return &EnchorProvider{
		SearchBaseURL: "https://api.enchor.us",
		FilesBaseURL:  "https://files.enchor.us",
		// Covers the whole body, so it must allow large charts with video.
		Client: &http.Client{Timeout: 30 * time.Minute},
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
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("enchor search: %w", err)
	}
	results := make([]SearchResult, 0, len(out.Data))
	for _, s := range out.Data {
		results = append(results, SearchResult{
			ProviderID: e.ProviderID(), ProviderSongID: s.MD5,
			Title: stripTags(s.Name), Artist: stripTags(s.Artist), Album: stripTags(s.Album),
			Genre: stripTags(s.Genre), Year: s.Year, Charter: stripTags(s.Charter),
			HasVideo: s.HasVideo, DurationMS: s.SongLength,
		})
	}
	return results, nil
}

// Download saves the .sng for providerSongID (its md5) into destDir.
func (e *EnchorProvider) Download(ctx context.Context, providerSongID, destDir string, onProgress ProgressFunc) (string, error) {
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
	meta, err := readSNGMetadata(tmp)
	if err != nil {
		return "", fmt.Errorf("enchor download: not a valid .sng: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}

	e.saveMu.Lock()
	defer e.saveMu.Unlock()
	path := freePath(destDir, songFileName(meta, providerSongID))
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}

type progressReader struct {
	r           io.Reader
	done, total int64
	last        int
	report      ProgressFunc
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	if percent := int(p.done * 100 / p.total); percent != p.last {
		p.last = percent
		p.report(percent)
	}
	return n, err
}

// readSNGMetadata parses the unmasked key/value block at the start of a .sng:
// "SNGPKG", version u32, xorMask [16], length u64, count u64, then pairs.
func readSNGMetadata(r io.ReaderAt) (map[string]string, error) {
	s := io.NewSectionReader(r, 0, 1<<20)
	var head struct {
		Magic         [6]byte
		Version       uint32
		Mask          [16]byte
		Length, Count uint64
	}
	if err := binary.Read(s, binary.LittleEndian, &head); err != nil || string(head.Magic[:]) != "SNGPKG" {
		return nil, fmt.Errorf("bad header")
	}
	readString := func() (string, error) {
		var n uint32
		if err := binary.Read(s, binary.LittleEndian, &n); err != nil || n > 64<<10 {
			return "", fmt.Errorf("bad metadata")
		}
		b := make([]byte, n)
		_, err := io.ReadFull(s, b)
		return string(b), err
	}
	meta := map[string]string{}
	for range min(head.Count, 256) {
		key, err := readString()
		if err != nil {
			return nil, err
		}
		if meta[key], err = readString(); err != nil {
			return nil, err
		}
	}
	return meta, nil
}

var (
	richTags     = regexp.MustCompile(`(?i)</?(color|size|b|i)\b[^>]*>`)
	illegalChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	reservedName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\.|$)`)
)

func stripTags(s string) string { return richTags.ReplaceAllString(s, "") }

// songFileName builds a Windows-safe "Artist - Title (Charter).sng".
func songFileName(meta map[string]string, fallback string) string {
	name := fallback
	if meta["name"] != "" {
		name = meta["name"]
		if meta["artist"] != "" {
			name = meta["artist"] + " - " + name
		}
		if meta["charter"] != "" {
			name += " (" + meta["charter"] + ")"
		}
	}
	name = illegalChars.ReplaceAllString(stripTags(strings.ToValidUTF8(name, "_")), "_")
	if runes := []rune(name); len(runes) > 120 {
		name = string(runes[:120])
	}
	if name = strings.Trim(name, " ."); name == "" {
		name = fallback
	}
	if reservedName.MatchString(name) {
		name = "_" + name
	}
	return name + ".sng"
}

// freePath returns a path in dir that does not exist yet, adding " (2)", etc.
func freePath(dir, name string) string {
	path := filepath.Join(dir, name)
	for i := 2; ; i++ {
		if _, err := os.Lstat(path); err != nil {
			return path // any real access problem is reported by the rename
		}
		path = filepath.Join(dir, fmt.Sprintf("%s (%d).sng", strings.TrimSuffix(name, ".sng"), i))
	}
}
