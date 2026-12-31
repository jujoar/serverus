package providers

import (
	"io"

	"serverus/internal/downloader/archive"
)

type progressReader struct {
	r           io.Reader
	done, total int64
	report      ProgressFunc
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		p.done += int64(n)
		p.report(p.done, p.total)
	}
	return n, err
}

// songFileName builds a Windows-safe "Artist - Title (Charter).sng".
func songFileName(meta map[string]string, fallback string) string {
	return archive.SongName(meta, fallback) + ".sng"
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
