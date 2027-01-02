package sheets

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// The kinds of entries.
const (
	KindTimecode = "timecode" // the video of one song, and when it starts
	KindLink     = "link"     // a pack, a highway, a background or another sheet
)

// What a linked file is for; "" if the sheet does not tell.
const (
	TargetPack       = "pack" // videos to merge into songs
	TargetHighway    = "highway"
	TargetBackground = "background"
)

// The layouts recognized.
const (
	LayoutPerformance = "performance"
	LayoutTimecodes   = "timecodes"
	LayoutMixed       = "mixed"
	LayoutGeneric     = "generic"
)

// Item is one entry of a sheet. Credits and notes are the sheet's own words.
type Item struct {
	ID        string `json:"id"` // set by Items
	Kind      string `json:"kind"`
	Tab       string `json:"tab"`
	Section   string `json:"section,omitempty"` // a heading above it
	Label     string `json:"label,omitempty"`   // the column, such as "Entire Set"
	Title     string `json:"title"`
	Artist    string `json:"artist,omitempty"`
	Charter   string `json:"charter,omitempty"`
	URL       string `json:"url,omitempty"`
	SourceURL string `json:"source_url,omitempty"` // of the chart
	Target    string `json:"target,omitempty"`
	Credit    string `json:"credit,omitempty"`
	Notes     string `json:"notes,omitempty"`
	Offset    *int   `json:"offset,omitempty"` // video_start_time, in ms
}

const (
	maxItems = 20_000
	maxText  = 500 // runes of one field
)

// clip keeps a field to a sane length, on one line.
func clip(s string) string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsControl(r) }), " ")
	if runes := []rune(s); len(runes) > maxText {
		s = string(runes[:maxText])
	}
	return strings.TrimSpace(s)
}

// collector gathers the items of a workbook, without repeats.
type collector struct {
	source string // of the sheet, so that IDs differ between sheets
	items  []Item
	seen   map[string]bool
	used   map[[2]int]bool // cells of the current tab an item was made of
}

func (c *collector) add(item Item) {
	if len(c.items) == maxItems {
		return
	}
	for _, field := range []*string{&item.Tab, &item.Section, &item.Label, &item.Title, &item.Artist, &item.Charter, &item.Credit, &item.Notes} {
		*field = clip(*field)
	}
	offset := ""
	if item.Offset != nil {
		offset = strconv.Itoa(*item.Offset)
	}
	sum := sha256.Sum256([]byte(strings.Join([]string{c.source, item.Kind, item.Tab, item.Section, item.Label,
		item.Title, item.Artist, item.Charter, item.URL, offset}, "\x00")))
	item.ID = hex.EncodeToString(sum[:12])
	if !c.seen[item.ID] {
		c.seen[item.ID] = true
		c.items = append(c.items, item)
	}
}

// Items reads the entries of a workbook, and which layout it follows. source
// names the sheet they came from.
func Items(source string, tabs []Tab) ([]Item, string) {
	c := &collector{source: source, seen: map[string]bool{}}
	var layouts []string
	for _, tab := range tabs {
		c.used = map[[2]int]bool{}
		layout := ""
		if c.timecodes(tab) {
			layout = LayoutTimecodes
		} else if c.performance(tab) || c.packs(tab) {
			layout = LayoutPerformance
		}
		// Whatever else links somewhere, such as the "Misc." links.
		c.generic(tab)
		if layout != "" && !slices.Contains(layouts, layout) {
			layouts = append(layouts, layout)
		}
	}
	switch len(layouts) {
	case 0:
		return c.items, LayoutGeneric
	case 1:
		return c.items, layouts[0]
	}
	return c.items, LayoutMixed
}

// header is a cell's text as a column name: lower-cased words.
func header(cell Cell) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(cell.Text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ")
}

func cellAt(row []Cell, column int) Cell {
	if column < 0 || column >= len(row) {
		return Cell{}
	}
	return row[column]
}

// address is where a cell leads: its link, else its text if that is one.
func address(cell Cell) string {
	if cell.Link != "" {
		return cell.Link
	}
	return webLink(cell.Text)
}

// targetOf guesses what a link is for from the words around it.
func targetOf(words ...string) string {
	all := strings.ToLower(strings.Join(words, " "))
	switch {
	case strings.Contains(all, "highway"):
		return TargetHighway
	case strings.Contains(all, "venue") || strings.Contains(all, "background"):
		return TargetBackground
	}
	return ""
}

// Link texts that name nothing by themselves.
var vague = []string{"", "download", "downloads", "link", "here", "click here", "click", "mirror", "dl", "get", "video"}

// generic makes an entry of every link no layout took.
func (c *collector) generic(tab Tab) {
	section := ""
	for r, row := range tab.Rows {
		filled, first := 0, ""
		for _, cell := range row {
			if cell.Text != "" {
				if filled++; first == "" && webLink(cell.Text) == "" && cell.Link == "" {
					first = cell.Text
				}
			}
		}
		for column, cell := range row {
			link := address(cell)
			if link == "" || c.used[[2]int{r, column}] || social(link) {
				continue
			}
			title := cell.Text
			if name := header(cell); slices.Contains(vague, name) || webLink(cell.Text) != "" {
				switch {
				case first != "" && name != "" && webLink(cell.Text) == "":
					title = first + " – " + cell.Text
				case first != "":
					title = first
				default:
					title = tab.Name
				}
			}
			c.add(Item{Kind: KindLink, Tab: tab.Name, Section: section, Title: title, URL: link,
				Target: targetOf(title, section, tab.Name)})
		}
		// A row of one unlinked cell heads what follows.
		if filled == 1 && first != "" {
			section = first
		}
	}
}
