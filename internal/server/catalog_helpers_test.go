package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"serverus/internal/scanner"
)

type listing struct {
	Sheets []catalogSheetView
	Items  []struct {
		ID, Title, Label, Host, Target string
		Offset                         *int
		Song                           *struct {
			ID    int64
			Video *struct {
				Name    string
				StartMS int `json:"start_ms"`
			}
		}
		URL string
	}
	Total, Videos, Links, Owned, Unread int
}

func (f *catalogFixture) list(t *testing.T, query string) listing {
	t.Helper()
	return decode[listing](t, request(f.admin, "GET", "/api/visuals/catalog?"+query), http.StatusOK)
}

func (f *catalogFixture) item(t *testing.T, view, title, label string) string {
	t.Helper()
	for _, item := range f.list(t, "view="+view+"&page_size=25").Items {
		if item.Title == title && (label == "" || item.Label == label) {
			return item.ID
		}
	}
	t.Fatalf("no %s entry %q", view, title)
	return ""
}

type finished struct {
	ID           string
	Status       string
	ErrorMessage string `json:"error_message"`
	Catalog      *struct {
		Target                             string
		Added, Unmatched, Skipped, Present int
		Detail                             string
	}
}

func (f *catalogFixture) await(t *testing.T, rec *httptest.ResponseRecorder) finished {
	t.Helper()
	queued := decode[finished](t, rec, http.StatusAccepted)
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		job := decode[finished](t, request(f.admin, "GET", "/api/games/clone-hero/downloads/"+queued.ID), http.StatusOK)
		if job.Status == "completed" || job.Status == "failed" {
			return job
		}
	}
	t.Fatal("the download did not end")
	return finished{}
}

func (f *catalogFixture) download(t *testing.T, id, body string) *httptest.ResponseRecorder {
	return sendJSON(f.admin, "POST", "/api/visuals/catalog/items/"+id+"/download", body)
}

// addSheet serves a workbook as a public sheet and adds it to the catalog.
func (f *catalogFixture) addSheet(t *testing.T, id string, workbook []byte) catalogSheetView {
	t.Helper()
	f.serve("/spreadsheets/d/"+id+"/export", workbook)
	body := `{"url":"https://docs.google.com/spreadsheets/d/` + id + `/edit"}`
	return decode[catalogSheetView](t, sendJSON(f.admin, "POST", "/api/visuals/catalog/sheets", body), http.StatusOK)
}

func (f *catalogFixture) upload(t *testing.T) {
	t.Helper()
	f.addSheet(t, testSheetID, testWorkbook())
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// tempFiles are files or folders Serverus made for a download and left behind.
func tempFiles(t *testing.T, dirs ...string) (found []string) {
	t.Helper()
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), scanner.TempPrefix) {
				found = append(found, e.Name())
			}
		}
	}
	return found
}
