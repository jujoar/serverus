package providers

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"serverus/internal/sngmeta"
)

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

var (
	illegalChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	reservedName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\.|$)`)
)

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
	name = illegalChars.ReplaceAllString(sngmeta.StripTags(strings.ToValidUTF8(name, "_")), "_")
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

// noteCount is one charted difficulty in enchor's metadata.
type noteCount struct {
	Instrument string `json:"instrument"`
	Difficulty string `json:"difficulty"`
	Count      int    `json:"count"`
}

// missingDifficulties applies the downcharter's rule to 5-fret Guitar and Bass:
// generate below Expert, else below Hard. It returns nil without any counts.
func missingDifficulties(counts []noteCount) *bool {
	if len(counts) == 0 {
		return nil
	}
	has := map[string]bool{}
	for _, c := range counts {
		if c.Count > 0 {
			has[c.Instrument+"/"+c.Difficulty] = true
		}
	}
	missing := false
	for _, inst := range []string{"guitar", "bass"} {
		var lower []string
		switch {
		case has[inst+"/expert"]:
			lower = []string{"hard", "medium", "easy"}
		case has[inst+"/hard"]:
			lower = []string{"medium", "easy"}
		}
		for _, level := range lower {
			missing = missing || !has[inst+"/"+level]
		}
	}
	return &missing
}
