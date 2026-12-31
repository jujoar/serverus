// Package resolve turns the links of song catalogs into file downloads. It tells
// which hosts can be downloaded from without a person, and fetches from those
// without letting a link reach this machine or its networks.
package resolve

import (
	"net/url"
	"path"
	"regexp"
	"strings"
)

// Kind is how a link is downloaded.
type Kind string

const (
	KindFile        Kind = "file"      // a .sng or .zip at a plain URL
	KindEnchor      Kind = "enchor"    // files.enchor.us
	KindGoogleDrive Kind = "gdrive"    // one Google Drive file
	KindDropbox     Kind = "dropbox"   // one shared Dropbox file
	KindShortener   Kind = "shortener" // judged again where it leads
	KindManual      Kind = "manual"    // needs a person, or is not a link at all
)

// Link is what is known of a URL without asking anyone.
type Link struct {
	Kind   Kind
	Host   string // a label such as "Google Drive" or "MEGA"; "" for no link
	Direct bool   // it can be downloaded without a person
}

// Hosts are compared whole or by their ".suffix", never as substrings.
var (
	manualHosts = map[string]string{"mega.nz": "MEGA", "mega.co.nz": "MEGA", "mediafire.com": "MediaFire"}
	shorteners  = []string{"bit.ly", "tinyurl.com", "t.co", "is.gd", "ow.ly", "buff.ly", "rebrand.ly", "cutt.ly", "shorturl.at"}
	driveID     = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// under reports whether host is domain or one of its subdomains.
func under(host, domain string) bool {
	return host == domain || strings.HasSuffix(host, "."+domain)
}

func hostOf(u *url.URL) string {
	return strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
}

// parse returns raw as an absolute http or https URL.
func parse(raw string) (*url.URL, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || hostOf(u) == "" {
		return nil, false
	}
	return u, true
}

// driveFile returns the file ID of a Google Drive file link.
func driveFile(u *url.URL) (string, bool) {
	host, parts := hostOf(u), strings.Split(strings.Trim(u.Path, "/"), "/")
	// "/u/0/..." only says which account of the visitor is asked.
	if len(parts) > 2 && parts[0] == "u" {
		parts = parts[2:]
	}
	var id string
	switch {
	case host == "drive.usercontent.google.com" && parts[0] == "download":
		id = u.Query().Get("id")
	case host != "drive.google.com" && host != "docs.google.com":
	case len(parts) > 2 && parts[0] == "file" && parts[1] == "d":
		id = parts[2]
	case parts[0] == "open" || parts[0] == "uc":
		id = u.Query().Get("id")
	}
	return id, driveID.MatchString(id)
}

// manual returns the label of a host that only a person can download from, or of
// a Google Drive page that is not one file.
func manual(u *url.URL) (string, bool) {
	host := hostOf(u)
	for domain, label := range manualHosts {
		if under(host, domain) {
			return label, true
		}
	}
	if host == "drive.google.com" || host == "docs.google.com" || host == "drive.usercontent.google.com" {
		if _, ok := driveFile(u); !ok {
			return "Google Drive", true
		}
	}
	// A shared folder, which Dropbox would zip without being a chart.
	if under(host, "dropbox.com") && (strings.HasPrefix(u.Path, "/sh/") || strings.HasPrefix(u.Path, "/scl/fo/")) {
		return "Dropbox", true
	}
	return "", false
}

// Classify judges raw by its parsed host and path alone.
func Classify(raw string) Link {
	u, ok := parse(raw)
	if !ok {
		return Link{Kind: KindManual}
	}
	if label, ok := manual(u); ok {
		return Link{Kind: KindManual, Host: label}
	}
	host := hostOf(u)
	if _, ok := driveFile(u); ok {
		return Link{Kind: KindGoogleDrive, Host: "Google Drive", Direct: true}
	}
	if under(host, "dropboxusercontent.com") ||
		under(host, "dropbox.com") && (strings.HasPrefix(u.Path, "/s/") || strings.HasPrefix(u.Path, "/scl/fi/")) {
		return Link{Kind: KindDropbox, Host: "Dropbox", Direct: true}
	}
	if host == "files.enchor.us" {
		return Link{Kind: KindEnchor, Host: "enchor.us", Direct: true}
	}
	for _, domain := range shorteners {
		if under(host, domain) {
			return Link{Kind: KindShortener, Host: host, Direct: true}
		}
	}
	if ext := strings.ToLower(path.Ext(u.Path)); ext == ".sng" || ext == ".zip" {
		return Link{Kind: KindFile, Host: host, Direct: true}
	}
	return Link{Kind: KindManual, Host: host}
}

// IsDirectDownload reports whether raw can be downloaded without a person.
func IsDirectDownload(raw string) bool { return Classify(raw).Direct }

// prepare rewrites a share link to the URL that gives the file itself.
func prepare(u *url.URL) *url.URL {
	host := hostOf(u)
	if id, ok := driveFile(u); ok && host != "drive.usercontent.google.com" {
		query := url.Values{"id": {id}, "export": {"download"}, "confirm": {"t"}}
		if key := u.Query().Get("resourcekey"); key != "" {
			query.Set("resourcekey", key)
		}
		return &url.URL{Scheme: "https", Host: "drive.usercontent.google.com", Path: "/download", RawQuery: query.Encode()}
	}
	if under(host, "dropbox.com") {
		next := *u
		query := next.Query()
		query.Set("dl", "1")
		next.RawQuery = query.Encode()
		return &next
	}
	return u
}
