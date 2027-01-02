package drive

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"serverus/internal/downloader/resolve"
	"serverus/internal/visuals/remote"
)

type rewriteTo struct{ addr string }

func (t rewriteTo) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme, clone.URL.Host = "http", t.addr
	return http.DefaultTransport.RoundTrip(clone)
}

func TestParse(t *testing.T) {
	for raw, want := range map[string]string{
		"https://drive.google.com/drive/folders/1AbCdEfGhIjK?usp=sharing": "1AbCdEfGhIjK",
		"https://drive.google.com/drive/u/0/folders/1AbCdEfGhIjK":         "1AbCdEfGhIjK",
		"https://drive.google.com/folderview?id=1AbCdEfGhIjK":             "1AbCdEfGhIjK",
	} {
		if ref, ok := Parse(raw); !ok || ref.ID != want {
			t.Errorf("Parse(%s) = %+v %v", raw, ref, ok)
		}
	}
	for _, raw := range []string{"https://drive.google.com/file/d/1AbCdEfGhIjK/view",
		"https://example.org/drive/folders/1AbCdEfGhIjK", "https://drive.google.com/drive/my-drive"} {
		if ref, ok := Parse(raw); ok {
			t.Errorf("Parse(%s) = %+v, want none", raw, ref)
		}
	}
	if ref, _ := Parse("https://drive.google.com/drive/folders/1AbCdEfGhIjK?resourcekey=0-k"); ref.ResourceKey != "0-k" {
		t.Errorf("resource key = %q", ref.ResourceKey)
	}
}

// listing is a page as Drive's embedded folder view writes it.
const listing = `<html><div class="flip-list-view"><div class="flip-entries">
<div class="flip-entry" id="entry-sub0000001" tabindex="0" role="link"><div class="flip-entry-info">
<a href="https://drive.google.com/drive/folders/sub0000001" target="_blank"><div class="flip-entry-title">3&#39;s &amp; 7&#39;s</div></a></div></div>
<div class="flip-entry" id="entry-doc0000001"><a href="https://docs.google.com/document/d/doc0000001/edit">
<div class="flip-entry-title">Read me</div></a></div>
<div class="flip-entry" id="entry-file000001"><a href="https://drive.google.com/file/d/file000001/view?usp=drive_web&amp;resourcekey=0-abc">
<div class="flip-entry-title">video.webm</div></a></div>
</div></div></html>`

func TestList(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/embeddedfolderview" && r.URL.Query().Get("id") == "root000001":
			io.WriteString(w, listing)
		case r.URL.Path == "/embeddedfolderview" && r.URL.Query().Get("id") == "private001":
			http.Redirect(w, r, "https://accounts.google.com/", http.StatusFound)
		case r.URL.Path == "/download" && r.URL.Query().Get("resourcekey") == "0-abc":
			w.Header().Set("Content-Disposition", `attachment; filename="video.webm"`)
			io.WriteString(w, "a video")
		default:
			http.NotFound(w, r)
		}
	}))
	defer web.Close()
	files := &resolve.Client{Transport: rewriteTo{web.Listener.Addr().String()}}
	folder := New(Ref{ID: "root000001"}, files)
	folder.Pause = 0
	nodes, err := folder.List(context.Background(), folder.Root())
	if err != nil || len(nodes) != 2 || !nodes[0].Dir || nodes[0].Name != "3's & 7's" || nodes[1].Name != "video.webm" {
		t.Fatalf("nodes = %+v %v", nodes, err)
	}
	body, _, err := folder.Open(context.Background(), nodes[1])
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := io.ReadAll(body); string(got) != "a video" {
		t.Errorf("content = %q", got)
	}
	for _, id := range []string{"private001", "missing001"} {
		if _, err := folder.List(context.Background(), remote.Node{ID: id}); !errors.Is(err, remote.ErrGone) {
			t.Errorf("%s = %v", id, err)
		}
	}
}
