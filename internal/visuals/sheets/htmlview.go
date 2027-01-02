package sheets

import (
	"encoding/xml"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// A sheet whose owner turned downloading off has no .xlsx export, but anyone can
// still read its web view: one page that names the tabs, and one table each.

// webTab is a tab of the web view.
type webTab struct{ name, gid string }

var (
	viewTab   = regexp.MustCompile(`items\.push\(\{name: "((?:[^"\\]|\\.)*)",[^}]*?gid: "(\d+)"`)
	viewTitle = regexp.MustCompile(`<title>([^<]*)</title>`)
	jsEscape  = regexp.MustCompile(`\\(x[0-9a-fA-F]{2}|u[0-9a-fA-F]{4}|.)`)
)

// unquote reads a JavaScript string's escapes.
func unquote(s string) string {
	return jsEscape.ReplaceAllStringFunc(s, func(esc string) string {
		if len(esc) > 2 {
			if r, err := strconv.ParseUint(esc[2:], 16, 32); err == nil {
				return string(rune(r))
			}
		}
		return esc[1:]
	})
}

// viewTabs reads the tabs and the title of a sheet's web view.
func viewTabs(page string) (tabs []webTab, title string) {
	for _, m := range viewTab.FindAllStringSubmatch(page, maxTabs) {
		tabs = append(tabs, webTab{unquote(m[1]), m[2]})
	}
	if m := viewTitle.FindStringSubmatch(page); m != nil {
		title = strings.TrimSuffix(xmlText(m[1]), " - Google Drive")
	}
	return tabs, title
}

func xmlText(s string) string {
	d := xml.NewDecoder(strings.NewReader("<t>" + s + "</t>"))
	d.Strict, d.Entity = false, xml.HTMLEntity
	var text string
	if d.Decode(&text) != nil {
		return s
	}
	return text
}

// span reads a colspan or rowspan.
func span(attrs []xml.Attr, name string, limit int) int {
	for _, a := range attrs {
		if a.Name.Local == name {
			if n, err := strconv.Atoi(a.Value); err == nil && n > 0 {
				return min(n, limit)
			}
		}
	}
	return 1
}

func attr(attrs []xml.Attr, name string) string {
	for _, a := range attrs {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// viewTable reads the table of one tab's page. As in a workbook, a merged cell
// has its text in its first place only.
func viewTable(page string) ([][]Cell, error) {
	from := strings.Index(page, "<table")
	to := strings.LastIndex(page, "</table>")
	if from < 0 || to < from {
		return nil, ErrNotSheet
	}
	d := xml.NewDecoder(strings.NewReader(page[from : to+len("</table>")]))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity

	var rows [][]Cell
	var row []Cell
	var cell *Cell
	var text strings.Builder
	covered := map[[2]int]bool{} // places a merged cell above or before takes
	column, cells, head := 0, 0, false
	for {
		token, err := d.Token()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, ErrNotSheet
		}
		switch t := token.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "thead":
				head = true
			case "tr":
				row, column = nil, 0
			case "td":
				if head || strings.Contains(attr(t.Attr, "class"), "freezebar") {
					continue
				}
				for covered[[2]int{len(rows), column}] {
					column++
				}
				wide, tall := span(t.Attr, "colspan", maxColumns), span(t.Attr, "rowspan", 1000)
				for r := range tall {
					for c := range wide {
						covered[[2]int{len(rows) + r, column + c}] = true
					}
				}
				if cells += wide * tall; cells > maxCells {
					return nil, ErrNotSheet
				}
				cell = &Cell{}
				text.Reset()
			case "a":
				if cell != nil && cell.Link == "" {
					cell.Link = viewLink(attr(t.Attr, "href"))
				}
			case "br":
				text.WriteByte('\n')
			}
		case xml.CharData:
			if cell != nil {
				text.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "thead":
				head = false
			case "td":
				if cell != nil && column < maxColumns {
					cell.Text = strings.TrimSpace(text.String())
					for len(row) < column {
						row = append(row, Cell{})
					}
					row = append(row, *cell)
				}
				if cell != nil {
					column++
				}
				cell = nil
			case "tr":
				if !head {
					if len(rows) == maxRows {
						return nil, ErrNotSheet
					}
					rows = append(rows, row)
				}
			}
		}
	}
}

// viewLink is a link of the web view, which goes by way of google.com/url.
func viewLink(href string) string {
	if u, err := url.Parse(href); err != nil || !u.IsAbs() {
		return "" // an anchor within the sheet
	}
	return webLink(href)
}
