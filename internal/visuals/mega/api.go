package mega

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"serverus/internal/downloader/resolve"
	"serverus/internal/visuals/remote"
)

var (
	// ErrQuota means MEGA's limit of free transfers for this IP address.
	ErrQuota = errors.New("the MEGA transfer limit is reached")
	ErrAPI   = errors.New("MEGA did not answer as expected")
)

const (
	apiURL = "https://g.api.mega.co.nz/cs"
	// maxAnswer bounds an answer, such as the listing of a large folder.
	maxAnswer = 32 << 20
	// quotaStatus is the HTTP status of the transfer limit.
	quotaStatus = 509
)

// Client asks MEGA's public API, without an account.
type Client struct {
	Transport http.RoundTripper
	Wait      time.Duration // before a retry; 0: one second, doubled each time
	sequence  atomic.Int64
}

// NewClient returns a client that reaches only public addresses.
func NewClient() *Client { return &Client{Transport: resolve.NewClient().Transport} }

func (c *Client) http() *http.Client {
	return &http.Client{Transport: c.Transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// apiError words MEGA's numbered errors. -3 means try again.
func apiError(code int) error {
	switch code {
	case -4, -17, -18: // too many requests, over quota, temporarily unavailable
		return ErrQuota
	case -2, -9, -11, -14, -16: // bad handle, gone, no access, bad key, taken down
		return remote.ErrGone
	}
	return fmt.Errorf("%w: error %d", ErrAPI, code)
}

// call sends one command. folder is the shared folder it concerns, if any.
func (c *Client) call(ctx context.Context, folder string, command map[string]any, out any) error {
	body, err := json.Marshal([]any{command})
	if err != nil {
		return err
	}
	wait := c.Wait
	if wait == 0 {
		wait = time.Second
	}
	for try := 0; ; try++ {
		query := url.Values{"id": {strconv.FormatInt(c.sequence.Add(1), 10)}}
		if folder != "" {
			query.Set("n", folder)
		}
		code, err := c.post(ctx, apiURL+"?"+query.Encode(), body, out)
		switch {
		case err != nil:
			return err
		case code == -3 && try < 4:
			select {
			case <-time.After(wait << try):
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		case code != 0:
			return apiError(code)
		}
		return nil
	}
}

// post returns MEGA's error number, or 0 after reading the answer into out.
func (c *Client) post(ctx context.Context, address string, body []byte, out any) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http().Do(req)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrAPI, err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case quotaStatus:
		return 0, ErrQuota
	default:
		return 0, fmt.Errorf("%w: %s", ErrAPI, res.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer))
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrAPI, err)
	}
	// An error is a number, alone or in the command's place.
	text := strings.Trim(strings.TrimSpace(string(raw)), "[]")
	if code, err := strconv.Atoi(text); err == nil && code < 0 {
		return code, nil
	}
	var answers []json.RawMessage
	if json.Unmarshal(raw, &answers) != nil || len(answers) != 1 || json.Unmarshal(answers[0], out) != nil {
		return 0, ErrAPI
	}
	return 0, nil
}
