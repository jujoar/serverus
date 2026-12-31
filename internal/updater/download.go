package updater

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"serverus/internal/diskspace"
)

const (
	sumsName    = "SHA256SUMS.txt"
	maxSums     = 64 << 10
	maxAsset    = 512 << 20
	idleTimeout = time.Minute // a download that stalls this long is dropped
)

func httpsOnly(req *http.Request, via []*http.Request) error {
	if req.URL.Scheme != "https" || len(via) >= 5 {
		return errors.New("refused redirect")
	}
	return nil
}

// checksum finds name in the text of a SHA256SUMS.txt.
func checksum(sums []byte, name string) (string, bool) {
	lines := bufio.NewScanner(bytes.NewReader(sums))
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			sum := strings.ToLower(fields[0])
			raw, err := hex.DecodeString(sum)
			return sum, err == nil && len(raw) == sha256.Size
		}
	}
	return "", false
}

// download fetches the asset called name of release into the file target, at
// most limit bytes, and returns its SHA-256. progress may be nil.
func (s *Service) download(ctx context.Context, release *Release, name, target string, limit int64,
	progress func(percent int)) (string, error) {
	a, ok := release.assets[name]
	if !ok {
		return "", coded(CodeBadRelease, fmt.Errorf("the release has no %s", name))
	}
	u, err := url.Parse(a.URL)
	if err != nil || !s.opts.AllowURL(u) || a.Size > limit {
		return "", coded(CodeBadRelease, fmt.Errorf("refused %s", name))
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	idle := time.AfterFunc(idleTimeout, cancel)
	defer idle.Stop()

	req, err := s.request(ctx, a.URL)
	if err != nil {
		return "", err
	}
	resp, err := s.opts.Client.Do(req)
	if err != nil {
		return "", coded(CodeNetwork, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", coded(CodeNetwork, fmt.Errorf("download %s: HTTP %d", name, resp.StatusCode))
	}
	f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hash := sha256.New()
	var written int64
	buf := make([]byte, 128<<10)
	for {
		n, err := resp.Body.Read(buf)
		idle.Reset(idleTimeout)
		if written += int64(n); written > limit {
			return "", coded(CodeBadRelease, fmt.Errorf("%s is too large", name))
		}
		hash.Write(buf[:n])
		if _, werr := f.Write(buf[:n]); werr != nil {
			if diskspace.IsDiskFull(werr) {
				return "", coded(CodeDiskFull, werr)
			}
			return "", werr
		}
		if progress != nil && a.Size > 0 {
			progress(int(min(written*100/a.Size, 100)))
		}
		if err == io.EOF {
			return hex.EncodeToString(hash.Sum(nil)), f.Close()
		}
		if err != nil {
			return "", coded(CodeNetwork, err)
		}
	}
}
