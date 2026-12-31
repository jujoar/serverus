package resolve

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	tests := map[string]Kind{
		"https://files.enchor.us/0123.sng":                        KindEnchor,
		"https://example.org/packs/Song%20Pack.ZIP":               KindFile,
		"http://example.org/a.sng?x=1":                            KindFile,
		"https://drive.google.com/file/d/1AbC_d-9/view?usp=share": KindGoogleDrive,
		"https://drive.google.com/open?id=1AbC":                   KindGoogleDrive,
		"https://drive.google.com/uc?export=download&id=1AbC":     KindGoogleDrive,
		"https://drive.google.com/u/1/uc?id=1AbC":                 KindGoogleDrive,
		"https://drive.usercontent.google.com/download?id=1AbC":   KindGoogleDrive,
		"https://drive.google.com/drive/folders/1AbC":             KindManual,
		"https://drive.google.com/drive/u/0/folders/1AbC":         KindManual,
		"https://drive.google.com/open?id=../x":                   KindManual,
		"https://www.dropbox.com/s/abc/song.zip?dl=0":             KindDropbox,
		"https://www.dropbox.com/scl/fi/abc/song.sng?rlkey=k":     KindDropbox,
		"https://dl.dropboxusercontent.com/s/abc/song":            KindDropbox,
		"https://www.dropbox.com/sh/abc/AAA?dl=0":                 KindManual,
		"https://www.dropbox.com/scl/fo/abc":                      KindManual,
		"https://bit.ly/3xyz":                                     KindShortener,
		"https://t.co/abc":                                        KindShortener,
		"https://mega.nz/file/abc#key":                            KindManual,
		"https://www.mediafire.com/file/abc/song.zip":             KindManual,
		"https://store.steampowered.com/app/1":                    KindManual,
		"ftp://example.org/song.zip":                              KindManual,
		"file:///C:/song.zip":                                     KindManual,
		"not a url":                                               KindManual,
		"":                                                        KindManual,
		// Hosts are compared whole, so these are nobody special.
		"https://usercontent.com/page":                 KindManual,
		"https://drive.usercontent.com/page":           KindManual,
		"https://cdn.googleusercontent.com/page":       KindManual,
		"https://dropbox.com.evil.example/s/abc":       KindManual,
		"https://evilmega.nz/a.zip":                    KindFile,
		"https://example.org/?u=https://bit.ly/abc":    KindManual,
		"https://example.org/drive.google.com/file/d/": KindManual,
	}
	for raw, want := range tests {
		got := Classify(raw)
		if got.Kind != want || got.Direct != (want != KindManual) || IsDirectDownload(raw) != got.Direct {
			t.Errorf("Classify(%q) = %+v, want %s", raw, got, want)
		}
	}
	// "%t.co%" would match "usercontent.com"; a host comparison does not.
	if got := Classify("https://drive.usercontent.google.com/download?id=1AbC"); got.Kind == KindShortener {
		t.Errorf("usercontent.com taken for t.co: %+v", got)
	}
	if got := Classify("https://usercontent.com/x"); got.Kind == KindShortener || got.Direct {
		t.Errorf("usercontent.com taken for t.co: %+v", got)
	}
}

func TestPublicAddresses(t *testing.T) {
	for raw, want := range map[string]bool{
		"93.184.216.34": true, "2606:4700::1111": true,
		"127.0.0.1": false, "::1": false, "10.0.0.1": false, "172.16.5.5": false, "192.168.1.1": false,
		"169.254.169.254": false, "100.100.1.2": false, "0.0.0.0": false, "::": false, "255.255.255.255": false,
		"224.0.0.1": false, "fe80::1": false, "fd00::1": false, "::ffff:192.168.1.1": false,
		"64:ff9b::a00:1": false, "2002:a00:1::": false,
	} {
		if got := public(netip.AddrPortFrom(netip.MustParseAddr(raw), 80)); got != want {
			t.Errorf("public(%s) = %v", raw, got)
		}
	}
}

// rewrite sends every request to a test server, keeping the host asked for.
type rewrite struct{ to *url.URL }

func (rt rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Host = req.URL.Host
	clone.URL.Scheme, clone.URL.Host = rt.to.Scheme, rt.to.Host
	return http.DefaultTransport.RoundTrip(clone)
}

func fake(t *testing.T, h http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	to, _ := url.Parse(srv.URL)
	return &Client{Transport: rewrite{to}}, srv
}

func read(t *testing.T, c *Client, raw string) (string, string, error) {
	t.Helper()
	f, err := c.Open(context.Background(), raw)
	if err != nil {
		return "", "", err
	}
	defer f.Body.Close()
	data, err := io.ReadAll(f.Body)
	return string(data), f.Name, err
}

func attach(w http.ResponseWriter, name, data string) {
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Content-Type", "application/octet-stream")
	io.WriteString(w, data)
}

func TestGoogleDriveConfirmationForm(t *testing.T) {
	var seen []string
	c, _ := fake(t, func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Host+r.URL.RequestURI())
		q := r.URL.Query()
		if q.Get("uuid") != "u-1" {
			http.SetCookie(w, &http.Cookie{Name: "download_warning", Value: "yes"})
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, `<html><form id="download-form" action="https://drive.usercontent.google.com/download" method="get">
				<input type="submit" value="Download anyway"/><input type="hidden" name="id" value="1AbC">
				<input type="hidden" name="confirm" value="t"><input type="hidden" name="uuid" value="u-1"></form></html>`)
			return
		}
		if _, err := r.Cookie("download_warning"); err != nil {
			t.Error("the cookie was not sent back")
		}
		attach(w, "pack.zip", "the file")
	})
	data, name, err := read(t, c, "https://drive.google.com/file/d/1AbC/view?resourcekey=0-k")
	if err != nil || data != "the file" || name != "pack.zip" {
		t.Fatalf("got %q %q %v", data, name, err)
	}
	if len(seen) != 2 || !strings.HasPrefix(seen[0], "drive.usercontent.google.com/download?") ||
		!strings.Contains(seen[0], "id=1AbC") || !strings.Contains(seen[0], "confirm=t") || !strings.Contains(seen[0], "resourcekey=0-k") {
		t.Errorf("asked %q", seen)
	}
}

func TestPagesThatAreNotTheFile(t *testing.T) {
	pages := map[string]string{
		"no form":            `<html>Quota exceeded</html>`,
		"form elsewhere":     `<form id="download-form" action="https://evil.example/download"><input name="id" value="1"></form>`,
		"form that loops":    `<form id="download-form" action="https://drive.usercontent.google.com/download"><input name="id" value="1"></form>`,
		"form without an id": `<form id="download-form" action="https://drive.usercontent.google.com/download"></form>`,
	}
	for name, page := range pages {
		asked := 0
		c, _ := fake(t, func(w http.ResponseWriter, r *http.Request) {
			asked++
			if r.Host == "evil.example" {
				t.Errorf("%s: followed to %s", name, r.Host)
			}
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, page)
		})
		if _, _, err := read(t, c, "https://drive.google.com/uc?id=1AbC"); !errors.Is(err, ErrNotAFile) || asked > 2 {
			t.Errorf("%s: %v after %d requests", name, err, asked)
		}
	}
}

func TestDropboxAsksForTheFile(t *testing.T) {
	c, _ := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Host == "www.dropbox.com" {
			if got := r.URL.Query(); got.Get("dl") != "1" || got.Get("rlkey") != "k" {
				t.Errorf("asked %s", r.URL.RawQuery)
			}
			http.Redirect(w, r, "https://uc1.dl.dropboxusercontent.com/cd/0/inline/abc", http.StatusFound)
			return
		}
		attach(w, "song.sng", "data")
	})
	if data, name, err := read(t, c, "https://www.dropbox.com/scl/fi/abc/song.sng?rlkey=k&dl=0"); err != nil || data != "data" || name != "song.sng" {
		t.Fatalf("got %q %q %v", data, name, err)
	}
}

func TestShorteners(t *testing.T) {
	c, _ := fake(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Host + r.URL.Path {
		case "bit.ly/drive":
			http.Redirect(w, r, "https://drive.google.com/file/d/1AbC/view", http.StatusMovedPermanently)
		case "bit.ly/mega":
			http.Redirect(w, r, "https://mega.nz/file/abc", http.StatusFound)
		case "drive.usercontent.google.com/download":
			attach(w, "from-drive.zip", "zipped")
		default:
			t.Errorf("asked %s%s", r.Host, r.URL.Path)
		}
	})
	if data, _, err := read(t, c, "https://bit.ly/drive"); err != nil || data != "zipped" {
		t.Errorf("to Drive: %q %v", data, err)
	}
	if _, _, err := read(t, c, "https://bit.ly/mega"); !errors.Is(err, ErrManual) {
		t.Errorf("to MEGA: %v", err)
	}
	if _, _, err := read(t, c, "https://mega.nz/file/abc"); !errors.Is(err, ErrManual) {
		t.Errorf("MEGA: %v", err)
	}
}

func TestRedirectCap(t *testing.T) {
	asked := 0
	c, _ := fake(t, func(w http.ResponseWriter, r *http.Request) {
		asked++
		http.Redirect(w, r, "/again-"+strconv.Itoa(asked)+".zip", http.StatusFound)
	})
	if _, _, err := read(t, c, "https://example.org/a.zip"); !errors.Is(err, ErrRedirects) || asked != MaxHops+1 {
		t.Errorf("%v after %d requests", err, asked)
	}
}

func TestGuardRefusesLocalAddresses(t *testing.T) {
	hit := false
	inner := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer inner.Close()
	port := inner.URL[strings.LastIndex(inner.URL, ":"):]
	for _, raw := range []string{inner.URL + "/a.zip", "http://localhost" + port + "/a.zip", "http://[::1]" + port + "/a.zip", "http://100.64.0.1/a.zip"} {
		if _, err := NewClient().Open(context.Background(), raw); !errors.Is(err, ErrBlocked) {
			t.Errorf("%s: %v", raw, err)
		}
	}
	// A server that may be reached cannot send us on to one that may not.
	outer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, inner.URL+"/secret.zip", http.StatusFound)
	}))
	defer outer.Close()
	allowed := netip.MustParseAddrPort(strings.TrimPrefix(outer.URL, "http://"))
	c := &Client{Transport: transport(func(ap netip.AddrPort) bool { return ap == allowed })}
	if _, err := c.Open(context.Background(), outer.URL+"/a.zip"); !errors.Is(err, ErrBlocked) {
		t.Errorf("redirect inward: %v", err)
	}
	if hit {
		t.Error("the local server was reached")
	}
}
