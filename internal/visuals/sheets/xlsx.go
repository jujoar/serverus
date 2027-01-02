// Package sheets reads community spreadsheets of visuals and video timecodes:
// an .xlsx export of Google Sheets, which keeps the links that a CSV loses.
package sheets

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

// ErrNotSheet means a file that is no readable workbook.
var ErrNotSheet = errors.New("not a readable .xlsx workbook")

// Bounds of a workbook, against one made to exhaust the memory.
const (
	maxPart    = 64 << 20 // one XML part, unpacked
	maxRows    = 100_000
	maxColumns = 64
	maxCells   = 1_000_000
	maxTabs    = 64
)

// Cell is the text shown in a cell and where it links, if anywhere.
type Cell struct {
	Text string
	Link string // http or https
}

// Tab is one sheet of a workbook. Rows[i] is row i+1, and a row holds its cells
// by column, up to the last one in use.
type Tab struct {
	Name string
	Rows [][]Cell
}

type workbook struct {
	parts  map[string]*zip.File
	shared []string
	cells  int
}

// Read returns the tabs of an .xlsx file, in the order of the workbook.
func Read(data []byte) ([]Tab, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, ErrNotSheet
	}
	w := &workbook{parts: map[string]*zip.File{}}
	for _, f := range zr.File {
		w.parts[f.Name] = f
	}
	var book struct {
		Sheets []struct {
			Name  string     `xml:"name,attr"`
			Attrs []xml.Attr `xml:",any,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := w.decode("xl/workbook.xml", &book); err != nil {
		return nil, err
	}
	rels, err := w.relationships("xl/workbook.xml")
	if err != nil {
		return nil, err
	}
	if err := w.sharedStrings("xl/sharedStrings.xml"); err != nil {
		return nil, err
	}
	var tabs []Tab
	for _, sheet := range book.Sheets {
		target := ""
		for _, a := range sheet.Attrs {
			if a.Name.Local == "id" && a.Name.Space != "" { // r:id, not sheetId
				target = rels[a.Value].target
			}
		}
		if target == "" || len(tabs) == maxTabs {
			continue
		}
		rows, err := w.worksheet(target)
		if err != nil {
			return nil, err
		}
		tabs = append(tabs, Tab{Name: sheet.Name, Rows: rows})
	}
	if len(tabs) == 0 {
		return nil, ErrNotSheet
	}
	return tabs, nil
}

// open reads a part, never more than maxPart of it.
func (w *workbook) open(name string) (io.ReadCloser, error) {
	f := w.parts[name]
	if f == nil || f.UncompressedSize64 > maxPart {
		return nil, fmt.Errorf("%w: part %s", ErrNotSheet, name)
	}
	r, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotSheet, err)
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(r, maxPart), r}, nil
}

func (w *workbook) decode(name string, v any) error {
	r, err := w.open(name)
	if err != nil {
		return err
	}
	defer r.Close()
	if err := xml.NewDecoder(r).Decode(v); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrNotSheet, name, err)
	}
	return nil
}

type relationship struct{ target string }

// relationships reads the links of a part to others and to the web, by ID. A
// part without a relationship file has none.
func (w *workbook) relationships(part string) (map[string]relationship, error) {
	dir, file := path.Split(part)
	name := dir + "_rels/" + file + ".rels"
	found := map[string]relationship{}
	if w.parts[name] == nil {
		return found, nil
	}
	var rels struct {
		Items []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
			Mode   string `xml:"TargetMode,attr"`
		} `xml:"Relationship"`
	}
	if err := w.decode(name, &rels); err != nil {
		return nil, err
	}
	for _, r := range rels.Items {
		target := r.Target
		if r.Mode != "External" {
			if strings.HasPrefix(target, "/") {
				target = strings.TrimPrefix(target, "/")
			} else {
				target = path.Join(dir, target)
			}
		}
		found[r.ID] = relationship{target}
	}
	return found, nil
}

// richText is a string of one or several formatted runs. Phonetic guides (rPh)
// are not part of it.
type richText struct {
	Text string `xml:"t"`
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (t richText) String() string {
	var b strings.Builder
	b.WriteString(t.Text)
	for _, r := range t.Runs {
		b.WriteString(r.Text)
	}
	return b.String()
}

func (w *workbook) sharedStrings(name string) error {
	if w.parts[name] == nil {
		return nil
	}
	var table struct {
		Items []richText `xml:"si"`
	}
	if err := w.decode(name, &table); err != nil {
		return err
	}
	for _, item := range table.Items {
		w.shared = append(w.shared, item.String())
	}
	return nil
}

// position reads a reference such as "AB12" as column 27, row 11, from 0.
func position(ref string) (column, row int, ok bool) {
	i := 0
	for ; i < len(ref) && i < 4 && ref[i] >= 'A' && ref[i] <= 'Z'; i++ {
		column = column*26 + int(ref[i]-'A') + 1
	}
	n, err := strconv.Atoi(ref[i:])
	return column - 1, n - 1, i > 0 && err == nil && n > 0
}
