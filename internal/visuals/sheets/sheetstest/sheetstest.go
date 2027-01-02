// Package sheetstest builds .xlsx workbooks for tests.
package sheetstest

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

// Cell is a cell of a fixture. Link is written as a relationship hyperlink,
// Formula as the cell's formula, with Text as its cached value.
type Cell struct{ Text, Link, Formula string }

// T is a cell of text, L one with a hyperlink, and F one with =HYPERLINK.
func T(text string) Cell       { return Cell{Text: text} }
func L(text, link string) Cell { return Cell{Text: text, Link: link} }
func F(text, link string) Cell {
	quote := func(s string) string { return strings.ReplaceAll(s, `"`, `""`) }
	return Cell{Text: text, Formula: fmt.Sprintf(`HYPERLINK("%s","%s")`, quote(link), quote(text))}
}

// Row is a row of cells.
func Row(cells ...Cell) []Cell { return cells }

// Tab is one sheet of the workbook.
type Tab struct {
	Name string
	Rows [][]Cell
}

func escape(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

const (
	mainNS = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	relNS  = `xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	pkgNS  = `xmlns="http://schemas.openxmlformats.org/package/2006/relationships"`
)

// Build returns the bytes of a workbook.
func Build(tabs ...Tab) []byte {
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	part := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			panic(err)
		}
		w.Write([]byte(body))
	}
	var shared []string
	var sheets, bookRels strings.Builder
	for i, tab := range tabs {
		n := i + 1
		fmt.Fprintf(&sheets, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, escape(tab.Name), n, n)
		fmt.Fprintf(&bookRels, `<Relationship Id="rId%d" Target="worksheets/sheet%d.xml"/>`, n, n)
		var data, links, rels strings.Builder
		for r, row := range tab.Rows {
			fmt.Fprintf(&data, `<row r="%d">`, r+1)
			for c, cell := range row {
				if cell == (Cell{}) {
					continue
				}
				ref := fmt.Sprintf("%c%d", 'A'+c, r+1)
				if cell.Formula != "" {
					fmt.Fprintf(&data, `<c r="%s" t="str"><f>%s</f><v>%s</v></c>`, ref, escape(cell.Formula), escape(cell.Text))
				} else {
					fmt.Fprintf(&data, `<c r="%s" t="s"><v>%d</v></c>`, ref, len(shared))
					shared = append(shared, cell.Text)
				}
				if cell.Link != "" {
					id := fmt.Sprintf("h%d_%d", r, c)
					fmt.Fprintf(&links, `<hyperlink ref="%s" r:id="%s"/>`, ref, id)
					fmt.Fprintf(&rels, `<Relationship Id="%s" Target="%s" TargetMode="External"/>`, id, escape(cell.Link))
				}
			}
			data.WriteString(`</row>`)
		}
		part(fmt.Sprintf("xl/worksheets/sheet%d.xml", n),
			`<worksheet `+mainNS+` `+relNS+`><sheetData>`+data.String()+`</sheetData><hyperlinks>`+links.String()+`</hyperlinks></worksheet>`)
		part(fmt.Sprintf("xl/worksheets/_rels/sheet%d.xml.rels", n), `<Relationships `+pkgNS+`>`+rels.String()+`</Relationships>`)
	}
	part("xl/workbook.xml", `<workbook `+mainNS+` `+relNS+`><sheets>`+sheets.String()+`</sheets></workbook>`)
	part("xl/_rels/workbook.xml.rels", `<Relationships `+pkgNS+`>`+bookRels.String()+`</Relationships>`)
	var table strings.Builder
	for _, s := range shared {
		// Two runs, as formatted text is stored.
		half := len([]rune(s)) / 2
		fmt.Fprintf(&table, `<si><r><t xml:space="preserve">%s</t></r><r><t xml:space="preserve">%s</t></r><rPh><t>ignored</t></rPh></si>`,
			escape(string([]rune(s)[:half])), escape(string([]rune(s)[half:])))
	}
	part("xl/sharedStrings.xml", `<sst `+mainNS+`>`+table.String()+`</sst>`)
	if err := zw.Close(); err != nil {
		panic(err)
	}
	return out.Bytes()
}
