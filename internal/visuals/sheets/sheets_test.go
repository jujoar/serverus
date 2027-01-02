package sheets

import (
	"errors"
	"slices"
	"testing"

	st "serverus/internal/visuals/sheets/sheetstest"
)

const linked = "https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWxYz/edit#gid=0"

func performanceTab() st.Tab {
	return st.Tab{Name: "Performance Mode", Rows: [][]st.Cell{
		st.Row(st.T("Guitar Hero Series"), st.Cell{}, st.Cell{}, st.Cell{}, st.Cell{}, st.Cell{}, st.T("Rock Band Series")),
		st.Row(st.T("Source"), st.T("Entire Set"), st.T("Singles"), st.T("Credit"), st.T("Notes"), st.Cell{},
			st.T("Source"), st.T("Entire Set"), st.T("Singles"), st.T("Credit"), st.T("Notes")),
		st.Row(st.T("Guitar Hero III"), st.L("Download", "https://drive.google.com/file/d/gh3ID/view"),
			st.F("Folder", "https://drive.google.com/drive/folders/abc"), st.T("Alice"), st.T("DLC included"), st.Cell{},
			st.T("Rock Band"), st.L("Download", "https://mega.nz/file/x#y"), st.Cell{}, st.T("Bob")),
		// A merged source cell: the row goes by the name above.
		st.Row(st.Cell{}, st.L("Download (SD)", "https://archive.org/download/gh3/sd.zip")),
		st.Row(),
		st.Row(st.T("Misc.")),
		st.Row(st.L("Highways", "https://example.org/highways.zip")),
		st.Row(st.F("Venues", "https://www.google.com/url?q=https%3A%2F%2Fexample.org%2Fvenues.zip&sa=D")),
		st.Row(st.L("Music Videos", linked)),
		st.Row(st.T("mailto"), st.L("Mail", "mailto:a@example.org"), st.L("Jump", "#gid=5")),
	}}
}

func timecodesTab() st.Tab {
	return st.Tab{Name: "Time Codes", Rows: [][]st.Cell{
		st.Row(st.T("Thanks to everyone who synced these")),
		st.Row(st.T("Artist"), st.T("Song"), st.T("Charter"), st.T("Source"), st.T("Offset"), st.T("Video Source"), st.T("Sync Credit"), st.T("Notes")),
		st.Row(st.T("Band"), st.T("Fire"), st.T("Alice"), st.L("Chart", "https://example.org/chart.zip"), st.T("-3400"),
			st.L("YouTube", "https://youtu.be/dQw4w9WgXcQ"), st.T("Sam"), st.T("HD")),
		st.Row(st.T("Band"), st.T("Water"), st.Cell{}, st.Cell{}, st.T("27000"), st.F("Video", "https://www.youtube.com/watch?v=aaaaaaaaaaa")),
		st.Row(st.T("Band"), st.T("No offset"), st.Cell{}, st.Cell{}, st.T("TBD"), st.Cell{}),
		st.Row(st.T("Band"), st.T("Offset only"), st.Cell{}, st.Cell{}, st.T("500")),
	}}
}

func TestReadKeepsBothKindsOfLinks(t *testing.T) {
	tabs, err := Read(st.Build(performanceTab(), timecodesTab()))
	if err != nil {
		t.Fatal(err)
	}
	if len(tabs) != 2 || tabs[0].Name != "Performance Mode" || tabs[1].Name != "Time Codes" {
		t.Fatalf("tabs = %+v", tabs)
	}
	relationship, formula := tabs[0].Rows[2][1], tabs[0].Rows[2][2]
	if relationship.Text != "Download" || relationship.Link != "https://drive.google.com/file/d/gh3ID/view" {
		t.Errorf("relationship hyperlink = %+v", relationship)
	}
	if formula.Text != "Folder" || formula.Link != "https://drive.google.com/drive/folders/abc" {
		t.Errorf("HYPERLINK formula = %+v", formula)
	}
	if got := tabs[0].Rows[7][0].Link; got != "https://example.org/venues.zip" {
		t.Errorf("google redirect = %q", got)
	}
	if mail := tabs[0].Rows[9]; mail[1].Link != "" || mail[2].Link != "" {
		t.Errorf("only web links are kept: %+v", mail)
	}
	if _, err := Read([]byte("Artist,Song")); !errors.Is(err, ErrNotSheet) {
		t.Errorf("a CSV: %v", err)
	}
}

func find(items []Item, title, label string) *Item {
	i := slices.IndexFunc(items, func(i Item) bool { return i.Title == title && (label == "" || i.Label == label) })
	if i < 0 {
		return &Item{}
	}
	return &items[i]
}

func TestPerformanceLayout(t *testing.T) {
	tabs, err := Read(st.Build(performanceTab()))
	if err != nil {
		t.Fatal(err)
	}
	items, layout := Items("sheet", tabs)
	if layout != LayoutPerformance || len(items) != 7 {
		t.Fatalf("layout %q, %d items: %+v", layout, len(items), items)
	}
	gh3 := find(items, "Guitar Hero III", "Entire Set")
	if gh3.Target != TargetPack || gh3.Section != "Guitar Hero Series" || gh3.Credit != "Alice" || gh3.Notes != "DLC included" {
		t.Errorf("GH3 = %+v", gh3)
	}
	if find(items, "Guitar Hero III", "Singles").URL != "https://drive.google.com/drive/folders/abc" {
		t.Error("the singles folder is missing")
	}
	if rb := find(items, "Rock Band", ""); rb.Section != "Rock Band Series" || rb.Credit != "Bob" {
		t.Errorf("the block beside = %+v", rb)
	}
	if !slices.ContainsFunc(items, func(i Item) bool {
		return i.Title == "Guitar Hero III" && i.URL == "https://archive.org/download/gh3/sd.zip"
	}) {
		t.Error("a merged source cell lost its second link")
	}
	if h := find(items, "Highways", ""); h.Target != TargetHighway || h.Section != "Misc." {
		t.Errorf("highways = %+v", h)
	}
	if v := find(items, "Venues", ""); v.Target != TargetBackground {
		t.Errorf("venues = %+v", v)
	}
	if host, _ := Classify(find(items, "Music Videos", "").URL); host != HostSheet {
		t.Errorf("linked sheet host = %q", host)
	}
}

func TestTimecodesLayout(t *testing.T) {
	tabs, err := Read(st.Build(timecodesTab()))
	if err != nil {
		t.Fatal(err)
	}
	items, layout := Items("sheet", tabs)
	if layout != LayoutTimecodes || len(items) != 3 {
		t.Fatalf("layout %q, items: %+v", layout, items)
	}
	fire, water, only := find(items, "Fire", ""), find(items, "Water", ""), find(items, "Offset only", "")
	if fire.Kind != KindTimecode || fire.Offset == nil || *fire.Offset != -3400 || fire.Artist != "Band" ||
		fire.Charter != "Alice" || fire.Credit != "Sam" || fire.Notes != "HD" ||
		fire.URL != "https://youtu.be/dQw4w9WgXcQ" || fire.SourceURL != "https://example.org/chart.zip" {
		t.Errorf("fire = %+v", fire)
	}
	if water.Offset == nil || *water.Offset != 27000 || water.URL != "https://www.youtube.com/watch?v=aaaaaaaaaaa" {
		t.Errorf("water = %+v", water)
	}
	if only.Offset == nil || *only.Offset != 500 || only.URL != "" {
		t.Errorf("a row without a video still has its offset: %+v", only)
	}
	again, _ := Items("sheet", tabs)
	other, _ := Items("other", tabs)
	if again[0].ID != items[0].ID || other[0].ID == items[0].ID {
		t.Error("IDs must be stable for a sheet and differ between sheets")
	}
}

func TestGenericLayout(t *testing.T) {
	tabs, err := Read(st.Build(st.Tab{Name: "My Highways", Rows: [][]st.Cell{
		st.Row(st.T("Name"), st.T("Link")),
		st.Row(st.T("Neon"), st.L("Download", "https://example.org/neon.png")),
		st.Row(st.T("Plain URL"), st.T("https://example.org/plain.zip")),
	}}))
	if err != nil {
		t.Fatal(err)
	}
	items, layout := Items("sheet", tabs)
	if layout != LayoutGeneric || len(items) != 2 {
		t.Fatalf("layout %q, items %+v", layout, items)
	}
	if items[0].Title != "Neon – Download" || items[0].Target != TargetHighway || items[1].Title != "Plain URL" {
		t.Errorf("items = %+v", items)
	}
}
