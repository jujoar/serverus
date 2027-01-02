package sheets

import (
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const viewPage = `<html><title>Old Sheet - Google Drive</title><script>
items.push({name: "Packs \x26 more", pageUrl: "x", gid: "7",initialSheet: ("7" == gid)})</script></html>`

// A table as the web view writes it: merged cells, links by way of google.com.
const tablePage = `<html><div><table class="waffle"><thead><tr><th></th><th>A</th></tr></thead><tbody>
<tr><th><div>1</div></th><td colspan="5"><a target="_blank" href="https://www.google.com/url?q=https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWxYz&amp;sa=D">New sheet</a></td></tr>
<tr><th><div>2</div></th><td colspan="2">Guitar Hero</td><td>Credits</td><td>Notes</td><td>Resources</td></tr>
<tr><th><div>3</div></th><td colspan="2">Links with &quot;Download&quot;</td><td>The people</td><td>Please read.</td></tr>
<tr><th><div>4</div></th><td rowspan="2">Game One</td><td><a href="https://www.google.com/url?q=https://drive.google.com/file/d/pack1/view&amp;sa=D">Download</a></td><td>Alice</td><td>Some<br>notes</td><td><a href="https://drive.google.com/drive/folders/highways001">Highways by Bo</a></td></tr>
<tr><th><div>5</div></th><td><a href="https://drive.google.com/drive/folders/folder00001">Gdrive</a></td><td>Carol</td></tr>
<tr><th><div>6</div></th><td colspan="2">Rock Band</td><td>why?</td></tr>
<tr><th><div>7</div></th><td>Game Three</td><td><a href="https://drive.google.com/file/d/pack3/view">Download</a></td><td><a href="https://twitter.com/someone">@Dan</a></td></tr>
<tr><th><div>8</div></th><td></td><td><a href="https://drive.google.com/file/d/pack4/view">Download</a></td></tr>
</tbody></table></div></html>`

// A sheet with downloading turned off is read from its web view.
func TestLoadFromWebView(t *testing.T) {
	const id = "1AbCdEfGhIjKlMnOpQrStUvWxYz"
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/spreadsheets/d/" + id + "/export":
			w.WriteHeader(http.StatusUnauthorized)
		case "/spreadsheets/d/" + id + "/htmlview":
			io.WriteString(w, viewPage)
		case "/spreadsheets/d/" + id + "/htmlview/sheet":
			if r.URL.Query().Get("gid") != "7" {
				http.NotFound(w, r)
				return
			}
			io.WriteString(w, tablePage)
		default:
			http.NotFound(w, r)
		}
	}))
	defer web.Close()
	ref, ok := Source("https://docs.google.com/spreadsheets/u/0/d/" + id + "/htmlview")
	if !ok || ref.Export != "https://docs.google.com/spreadsheets/d/"+id+"/export?format=xlsx" {
		t.Fatalf("ref = %+v", ref)
	}
	client := &http.Client{Transport: rewrite{web.Listener.Addr().String()}}
	tabs, name, err := Load(context.Background(), client, ref)
	if err != nil || name != "Old Sheet" || len(tabs) != 1 || tabs[0].Name != "Packs & more" {
		t.Fatalf("load = %q %+v %v", name, tabs, err)
	}
	items, layout := Items("s", tabs)
	var got []string
	for _, i := range items {
		got = append(got, strings.Join([]string{i.Section, i.Title, i.Target, i.Credit, i.Notes}, "|"))
	}
	want := []string{
		"Guitar Hero|Game One|pack|Alice|Some notes",
		"Guitar Hero|Game One|pack|Carol|",
		"Rock Band|Game Three|pack|@Dan|",
		"Rock Band|Game Three|pack||",
	}
	if layout != LayoutPerformance || len(items) != 6 {
		t.Fatalf("%s, %d items: %q", layout, len(items), got)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("item %d = %q, want %q", i, got[i], w)
		}
	}
	if items[4].URL != "https://docs.google.com/spreadsheets/d/"+id || items[5].Target != TargetHighway {
		t.Errorf("resources = %+v", items[4:])
	}
}

// Merged cells of the timecodes: a row without an artist or a title has those of
// the row above.
func TestTimecodeMergedCells(t *testing.T) {
	row := func(texts ...string) (cells []Cell) {
		for _, text := range texts {
			cells = append(cells, Cell{Text: text})
		}
		return cells
	}
	items, _ := Items("s", []Tab{{Name: "Codes", Rows: [][]Cell{
		row("Artist", "Song", "Charter", "Offset", "Video Source"),
		row("(Sorted)", "(Sorted)", "", "", "https://www.4kdownload.com/products"),
		row("Band", "Fire", "Alice", "1", "https://youtu.be/dQw4w9WgXcQ"),
		row("", "Water", "Bob", "2", "https://youtu.be/aaaaaaaaaaa"),
		row("", "", "", "3", "https://youtu.be/bbbbbbbbbbb"),
	}}})
	var got []string
	for _, i := range items {
		got = append(got, i.Artist+"|"+i.Title+"|"+i.Charter)
	}
	want := "Band|Fire|Alice Band|Water|Bob Band|Water|Bob"
	if strings.Join(got, " ") != want {
		t.Errorf("items = %q", got)
	}
}

// A title that is a number keeps no ".0".
func TestNumberCells(t *testing.T) {
	var row xmlRow
	if err := xml.Unmarshal([]byte(`<row><c r="A1"><v>1234.0</v></c><c r="B1"><v>-3.5</v></c><c r="C1" t="str"><v>2.0</v></c></row>`), &row); err != nil {
		t.Fatal(err)
	}
	g := &grid{w: &workbook{}, formulas: map[string]string{}}
	g.add(row, 0)
	var got []string
	for _, cell := range g.rows[0] {
		got = append(got, cell.Text)
	}
	if strings.Join(got, " ") != "1234 -3.5 2.0" {
		t.Errorf("cells = %q", got)
	}
}
