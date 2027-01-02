package ytdlp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"

	"serverus/internal/diskspace"
)

var (
	// ErrChecksum means a download that is not the file its release names.
	ErrChecksum = errors.New("the SHA-256 checksum does not match the release")
	errRelease  = errors.New("the release could not be downloaded")
)

// The largest file and the largest text a release is allowed to give.
const (
	maxBinary = 400 << 20
	maxText   = 4 << 20
)

// releaseClient follows redirects only where allow says.
func releaseClient(allow func(*url.URL) bool) *http.Client {
	return &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 5 || !allow(req.URL) {
			return fmt.Errorf("%w: redirect to %s refused", errRelease, req.URL.Host)
		}
		return nil
	}}
}

type asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"` // "sha256:…", which GitHub computes itself
}

type release struct {
	Tag    string  `json:"tag_name"`
	Assets []asset `json:"assets"`
}

func (r release) asset(name string) (asset, error) {
	i := slices.IndexFunc(r.Assets, func(a asset) bool { return a.Name == name })
	if i < 0 {
		return asset{}, fmt.Errorf("%w: release %s has no %s", errRelease, r.Tag, name)
	}
	return r.Assets[i], nil
}

func (m *Manager) get(ctx context.Context, address string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Serverus")
	res, err := m.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errRelease, err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("%w: %s", errRelease, res.Status)
	}
	return res, nil
}

func (m *Manager) text(ctx context.Context, address string) ([]byte, error) {
	res, err := m.get(ctx, address)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(io.LimitReader(res.Body, maxText))
}

func (m *Manager) latest(ctx context.Context, repo string) (release, error) {
	var r release
	data, err := m.text(ctx, m.API+"/repos/"+repo+"/releases/latest")
	if err == nil {
		err = json.Unmarshal(data, &r)
	}
	if err == nil && r.Tag == "" {
		err = fmt.Errorf("%w: no release of %s", errRelease, repo)
	}
	return r, err
}

// fetch downloads the asset name of a release into a temporary file of m.Dir,
// and returns it only if its SHA-256 is the one sumsName lists. The caller
// renames or removes it.
func (m *Manager) fetch(ctx context.Context, r release, name, sumsName string, progress func(done, total int64)) (string, error) {
	file, err := r.asset(name)
	if err != nil {
		return "", err
	}
	list, err := r.asset(sumsName)
	if err != nil {
		return "", err
	}
	sums, err := m.text(ctx, list.URL)
	if err != nil {
		return "", err
	}
	want, ok := findSum(sums, name)
	// GitHub's own digest, where it gives one, has to agree.
	if digest, has := strings.CutPrefix(file.Digest, "sha256:"); !ok || (has && !strings.EqualFold(digest, want)) {
		return "", ErrChecksum
	}
	res, err := m.get(ctx, file.URL)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.ContentLength > maxBinary {
		return "", fmt.Errorf("%w: %s is too large", errRelease, name)
	}
	if err := diskspace.CheckSpace(m.Dir, uint64(max(res.ContentLength, 0))); errors.Is(err, diskspace.ErrInsufficientSpace) {
		return "", err
	}
	tmp, err := os.CreateTemp(m.Dir, tempPrefix+"*")
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, hash, &counter{total: res.ContentLength, report: progress}),
		io.LimitReader(res.Body, maxBinary+1))
	if err = errors.Join(err, tmp.Close()); err == nil && n > maxBinary {
		err = fmt.Errorf("%w: %s is too large", errRelease, name)
	}
	if err == nil && hex.EncodeToString(hash.Sum(nil)) != want {
		err = ErrChecksum
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}

type counter struct {
	done, total int64
	report      func(done, total int64)
}

func (c *counter) Write(b []byte) (int, error) {
	c.done += int64(len(b))
	c.report(c.done, max(c.total, 0))
	return len(b), nil
}
