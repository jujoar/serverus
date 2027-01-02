package sheets

import (
	"net/url"
	"regexp"
	"strings"
)

// A quoted string of a formula, where "" stands for a quote.
const quoted = `"((?:[^"]|"")*)"`

var hyperlink = regexp.MustCompile(`(?i)\bHYPERLINK\(\s*` + quoted + `(?:\s*[,;]\s*` + quoted + `)?`)

// hyperlinkFormula reads =HYPERLINK("url","label"). An address that is computed
// rather than written out is not followed.
func hyperlinkFormula(formula string) (link, label string) {
	m := hyperlink.FindStringSubmatch(formula)
	if m == nil {
		return "", ""
	}
	unquote := func(s string) string { return strings.ReplaceAll(s, `""`, `"`) }
	return unquote(m[1]), unquote(m[2])
}

const maxLink = 2048

// webLink keeps http and https addresses, without Google's redirect around them;
// anything else is "".
func webLink(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || len(raw) > maxLink || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return ""
	}
	if strings.EqualFold(u.Hostname(), "www.google.com") && u.Path == "/url" {
		if q := u.Query().Get("q"); q != "" && q != raw {
			return webLink(q)
		}
	}
	return raw
}
