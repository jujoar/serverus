package sheets

import (
	"cmp"
	"strconv"
	"strings"
)

// timeColumns are where a "Music Video Time Codes" table keeps each field; -1
// where it has none.
type timeColumns struct {
	artist, song, charter, source, offset, video, credit, notes int
}

// timeHeader reads a header row: it needs an artist, a song and an offset.
func timeHeader(row []Cell) (timeColumns, bool) {
	c := timeColumns{-1, -1, -1, -1, -1, -1, -1, -1}
	set := func(column *int, at int) {
		if *column < 0 {
			*column = at
		}
	}
	for i, cell := range row {
		switch name := header(cell); {
		case name == "artist":
			set(&c.artist, i)
		case name == "song" || name == "title" || name == "song title" || name == "song name":
			set(&c.song, i)
		case name == "charter":
			set(&c.charter, i)
		case strings.Contains(name, "offset") && len(name) < 40:
			set(&c.offset, i)
		case strings.HasPrefix(name, "video") && len(name) < 30:
			set(&c.video, i)
		case name == "source" || name == "chart source" || name == "chart":
			set(&c.source, i)
		case strings.Contains(name, "sync") && len(name) < 30:
			set(&c.credit, i)
		case name == "notes" || name == "note":
			set(&c.notes, i)
		}
	}
	return c, c.artist >= 0 && c.song >= 0 && c.offset >= 0
}

// ParseOffset reads an offset in whole milliseconds, which may be negative; nil
// if the cell does not hold one within a day.
func ParseOffset(text string) *int {
	clean := strings.NewReplacer("−", "-", "–", "-", ",", "", " ", "", "\u00a0", "").Replace(strings.TrimSpace(text))
	clean = strings.TrimSuffix(strings.ToLower(clean), "ms")
	// A number cell may be written as "27000.0".
	if whole, decimals, found := strings.Cut(clean, "."); found && strings.Trim(decimals, "0") == "" {
		clean = whole
	}
	ms, err := strconv.Atoi(clean)
	if err != nil || ms < -24*60*60*1000 || ms > 24*60*60*1000 {
		return nil
	}
	return &ms
}

// timecodes reads the rows below each header of the tab; false if it has none.
func (c *collector) timecodes(tab Tab) bool {
	var columns timeColumns
	var song struct{ title, artist, charter string } // of the row above
	found := false
	for r, row := range tab.Rows {
		if next, ok := timeHeader(row); ok {
			columns, found = next, true
			c.take(r, row)
			continue
		}
		if !found {
			continue
		}
		text := func(column int) string { return cellAt(row, column).Text }
		title, offset := text(columns.song), ParseOffset(text(columns.offset))
		video := address(cellAt(row, columns.video))
		if video == "" { // the link may sit in another column
			for i, cell := range row {
				if host, _ := Classify(address(cell)); i != columns.source && host == HostYouTube {
					video = address(cell)
					break
				}
			}
		}
		// Merged cells: a row without its artist has that of the row above, and
		// one without a title is another video of that song.
		artist, charter := text(columns.artist), text(columns.charter)
		if title == "" && artist == "" {
			title, artist, charter = song.title, song.artist, cmp.Or(charter, song.charter)
		} else if artist == "" {
			artist = song.artist
		}
		song.title, song.artist, song.charter = title, artist, charter
		if title == "" || (offset == nil && video == "") {
			continue
		}
		c.take(r, row)
		// Without an offset, only a link that gives a video says anything.
		if host, _ := Classify(video); offset == nil && (host == HostManual || host == HostSheet) {
			continue
		}
		c.add(Item{Kind: KindTimecode, Tab: tab.Name, Title: title, Artist: artist,
			Charter: charter, URL: video, SourceURL: address(cellAt(row, columns.source)),
			Credit: text(columns.credit), Notes: text(columns.notes), Offset: offset})
	}
	return found
}

// take marks a row as used, so that its links make no entries of their own.
func (c *collector) take(r int, row []Cell) {
	for column := range row {
		c.used[[2]int{r, column}] = true
	}
}
