package resolve

import (
	"html"
	"io"
	"net/url"
	"regexp"
	"strings"
)

// Google Drive shows a page instead of a file it cannot scan for viruses. Its
// form holds what has to be sent back to get the file.
var (
	form      = regexp.MustCompile(`(?is)<form\b([^>]*)>(.*?)</form>`)
	input     = regexp.MustCompile(`(?is)<input\b([^>]*)>`)
	attribute = regexp.MustCompile(`(?s)([a-zA-Z-]+)\s*=\s*"([^"]*)"`)
)

const maxPage = 1 << 20

func attributes(tag string) map[string]string {
	found := map[string]string{}
	for _, m := range attribute.FindAllStringSubmatch(tag, -1) {
		found[strings.ToLower(m[1])] = html.UnescapeString(m[2])
	}
	return found
}

// confirmation returns where the download form of a Google Drive page leads. Only
// a form that stays on Google Drive is followed.
func confirmation(page *url.URL, body io.Reader) (*url.URL, bool) {
	if _, ok := driveFile(page); !ok {
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(body, maxPage))
	if err != nil {
		return nil, false
	}
	for _, f := range form.FindAllStringSubmatch(string(raw), -1) {
		attrs := attributes(f[1])
		if attrs["id"] != "download-form" {
			continue
		}
		action, err := page.Parse(attrs["action"])
		if err != nil || action.Scheme != "https" || !strings.EqualFold(action.Host, "drive.usercontent.google.com") {
			return nil, false
		}
		query := action.Query()
		for _, i := range input.FindAllStringSubmatch(f[2], -1) {
			if field := attributes(i[1]); field["name"] != "" {
				query.Set(field["name"], field["value"])
			}
		}
		action.RawQuery = query.Encode()
		return action, query.Get("id") != ""
	}
	return nil, false
}
