package sheets

import (
	"net/url"
	"path"
	"slices"
	"strings"

	"serverus/internal/downloader/resolve"
	"serverus/internal/visuals/drive"
	"serverus/internal/visuals/mega"
	"serverus/internal/visuals/ytdlp"
)

// How an entry of the catalog can be had.
const (
	HostDirect  = "direct"  // a file Serverus downloads itself
	HostDrive   = "drive"   // one Google Drive file
	HostYouTube = "youtube" // one video, downloaded with yt-dlp
	HostMega    = "mega"    // a MEGA file or folder
	HostFolder  = "folder"  // a shared Google Drive folder
	HostSheet   = "sheet"   // another Google Sheet, to add to the catalog
	HostManual  = "manual"  // captchas and pages: by hand, then import
	HostNone    = "none"    // no link
)

var mediaExts = []string{".mp4", ".webm", ".ogv", ".avi", ".mpeg", ".png", ".jpg", ".jpeg", ".webp", ".zip"}

// Classify judges a link by its parsed host and path alone. name says which host
// it is where that helps: "MEGA", "Google Drive" (a folder) or a domain.
func Classify(raw string) (host, name string) {
	if raw == "" {
		return HostNone, ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return HostManual, ""
	}
	domain := strings.ToLower(u.Hostname())
	if _, ok := Source(raw); ok {
		return HostSheet, "Google Sheets"
	}
	if _, ok := ytdlp.VideoURL(raw); ok {
		return HostYouTube, "YouTube"
	}
	if _, ok := mega.Parse(raw); ok {
		return HostMega, "MEGA"
	}
	if _, ok := drive.Parse(raw); ok {
		return HostFolder, "Google Drive"
	}
	switch link := resolve.Classify(raw); {
	case link.Kind == resolve.KindGoogleDrive:
		return HostDrive, link.Host
	case link.Direct:
		return HostDirect, link.Host
	case slices.Contains([]string{"MEGA", "MediaFire", "Google Drive", "Dropbox"}, link.Host):
		return HostManual, link.Host
	// An item of the Internet Archive; its other pages are pages.
	case (domain == "archive.org" || domain == "www.archive.org") && strings.HasPrefix(u.Path, "/download/") &&
		path.Ext(u.Path) != "":
		return HostDirect, "archive.org"
	case slices.Contains(mediaExts, strings.ToLower(path.Ext(u.Path))):
		return HostDirect, link.Host
	default:
		return HostManual, link.Host
	}
}

// IsFolder reports whether raw is a shared folder, of which only what has a
// place is downloaded.
func IsFolder(raw string) bool {
	if link, ok := mega.Parse(raw); ok {
		return link.Folder && link.File == ""
	}
	_, ok := drive.Parse(raw)
	return ok
}

// Fetchable reports whether Serverus can download what raw points to, be it one
// file or a folder.
func Fetchable(raw string) bool {
	host, _ := Classify(raw)
	return host == HostMega || host == HostFolder || Downloadable(raw)
}

// Downloadable reports whether raw is one file at a plain address. It is the
// gate of the download client, which judges every redirect again.
func Downloadable(raw string) bool {
	host, _ := Classify(raw)
	return host == HostDirect || host == HostDrive
}
