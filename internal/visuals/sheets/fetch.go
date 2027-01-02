package sheets

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"serverus/internal/downloader/resolve"
)

var (
	// ErrPrivate means a sheet that cannot be read without signing in.
	ErrPrivate  = errors.New("the sheet is not shared publicly")
	ErrFetch    = errors.New("the sheet could not be downloaded")
	ErrTooLarge = errors.New("the sheet is too large")
)

// MaxFile bounds a workbook as downloaded or uploaded.
const MaxFile = 64 << 20

var sheetID = regexp.MustCompile(`^[A-Za-z0-9_-]{20,}$`)

// Ref names a public Google Sheet.
type Ref struct {
	ID     string // of the spreadsheet
	Export string // where its .xlsx is
	View   string // its web view; "" for a sheet published to the web
}

// Source reads any address of a public Google Sheet: its edit or view page, or
// the one of a sheet published to the web.
func Source(raw string) (Ref, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !strings.EqualFold(u.Hostname(), "docs.google.com") {
		return Ref{}, false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) > 3 && parts[0] == "spreadsheets" && parts[1] == "u" { // which account of the visitor
		parts = append(parts[:1], parts[3:]...)
	}
	if len(parts) < 3 || parts[0] != "spreadsheets" || parts[1] != "d" {
		return Ref{}, false
	}
	const base = "https://docs.google.com/spreadsheets/d/"
	if parts[2] == "e" && len(parts) > 3 && sheetID.MatchString(parts[3]) {
		return Ref{ID: parts[3], Export: base + "e/" + parts[3] + "/pub?output=xlsx"}, true
	}
	if !sheetID.MatchString(parts[2]) {
		return Ref{}, false
	}
	return Ref{ID: parts[2], Export: base + parts[2] + "/export?format=xlsx", View: base + parts[2] + "/htmlview"}, true
}

// NewClient returns a client for exports: public addresses only, and redirects
// only within Google.
func NewClient() *http.Client {
	return &http.Client{Transport: resolve.NewClient().Transport, Timeout: 3 * time.Minute, CheckRedirect: checkRedirect}
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	host := strings.ToLower(req.URL.Hostname())
	switch {
	case host == "accounts.google.com": // the sign-in page
		return ErrPrivate
	case len(via) < 5 && req.URL.Scheme == "https" && (host == "docs.google.com" || strings.HasSuffix(host, ".googleusercontent.com")):
		return nil
	}
	return fmt.Errorf("%w: redirect to %s refused", ErrFetch, host)
}

// Load reads the tabs of a sheet: from its .xlsx export, or from its web view
// if the owner turned downloading off. name is its title, if Google says it.
func Load(ctx context.Context, client *http.Client, ref Ref) (tabs []Tab, name string, err error) {
	data, name, err := Fetch(ctx, client, ref)
	switch {
	case errors.Is(err, ErrPrivate) && ref.View != "":
		return loadView(ctx, client, ref)
	case err != nil:
		return nil, "", err
	}
	tabs, err = Read(data)
	return tabs, name, err
}

func loadView(ctx context.Context, client *http.Client, ref Ref) ([]Tab, string, error) {
	page, _, err := get(ctx, client, ref.View, true)
	if err != nil {
		return nil, "", err
	}
	list, title := viewTabs(string(page))
	if len(list) == 0 {
		list = []webTab{{title, "0"}}
	}
	var tabs []Tab
	total := 0
	for _, t := range list {
		page, _, err := get(ctx, client, ref.View+"/sheet?headers=true&gid="+t.gid, true)
		if err != nil {
			return nil, "", err
		}
		if total += len(page); total > MaxFile {
			return nil, "", ErrTooLarge
		}
		rows, err := viewTable(string(page))
		if err != nil {
			return nil, "", err
		}
		tabs = append(tabs, Tab{Name: t.name, Rows: rows})
	}
	return tabs, title, nil
}

// Fetch downloads the .xlsx of a sheet. name is its title, if Google says it.
func Fetch(ctx context.Context, client *http.Client, ref Ref) (data []byte, name string, err error) {
	data, header, err := get(ctx, client, ref.Export, false)
	if err != nil {
		return nil, "", err
	}
	_, params, _ := mime.ParseMediaType(header.Get("Content-Disposition"))
	file := params["filename"]
	return data, strings.TrimSuffix(file, path.Ext(file)), nil
}

// get reads one address of a sheet. Where a file is asked for, a page in its
// place means the sheet gives none.
func get(ctx context.Context, client *http.Client, address string, page bool) ([]byte, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, err
	}
	res, err := client.Do(req)
	if errors.Is(err, ErrPrivate) {
		return nil, nil, ErrPrivate
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	defer res.Body.Close()
	kind, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusNotFound:
		return nil, nil, ErrPrivate
	case res.StatusCode != http.StatusOK:
		return nil, nil, fmt.Errorf("%w: %s", ErrFetch, res.Status)
	case !page && kind == "text/html":
		return nil, nil, ErrPrivate
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, MaxFile+1))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	if len(data) > MaxFile {
		return nil, nil, ErrTooLarge
	}
	return data, res.Header, nil
}
