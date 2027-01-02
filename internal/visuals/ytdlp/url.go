// Package ytdlp finds, installs and runs yt-dlp, which downloads the videos of
// YouTube links, and the JavaScript runtime it needs for that. Nothing is
// downloaded unless an admin asks for it, and nothing it downloads is used
// before its SHA-256 matches the release's own.
package ytdlp

import (
	"net/url"
	"regexp"
	"strings"
)

var videoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// VideoURL returns the address of the one video raw names, rebuilt from its ID,
// so that nothing else of a link from a spreadsheet reaches yt-dlp. It is false
// for anything but an http or https link to a YouTube video.
func VideoURL(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return "", false
	}
	if port := u.Port(); port != "" && port != "80" && port != "443" {
		return "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	id := ""
	switch strings.ToLower(u.Hostname()) {
	case "youtu.be":
		id = parts[0]
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com",
		"youtube-nocookie.com", "www.youtube-nocookie.com":
		switch {
		case len(parts) == 1 && parts[0] == "watch":
			id = u.Query().Get("v")
		case len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "embed" || parts[0] == "live" || parts[0] == "v"):
			id = parts[1]
		}
	}
	if !videoID.MatchString(id) {
		return "", false
	}
	return "https://www.youtube.com/watch?v=" + id, true
}
