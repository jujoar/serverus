package updater

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"1.3.0", "1.2.0", true}, {"v1.2.1", "1.2.0", true}, {"2.0.0", "1.99.99", true},
		{"1.10.0", "1.9.0", true}, {"1.2.0", "1.2.0", false}, {"v1.2.0", "1.2.0", false},
		{"1.1.9", "1.2.0", false}, {"1.2.0", "1.2.0-rc1", true}, {"1.2.0-rc1", "1.2.0", false},
		{"1.3.0+build.5", "1.2.0", true}, {"1.3", "1.2.0", false}, {"latest", "1.2.0", false},
		{"1.-3.0", "1.2.0", false}, {"1.3.0", "dev", false},
	} {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestCheckUsesTheETag(t *testing.T) {
	gh := newGitHub(t, "v1.3.0")
	f := newFixture(t, gh, false)
	f.check(t)
	first := f.Status()
	if !first.Available || first.Latest.Version != "1.3.0" || first.Latest.Notes != "## New\n- things" ||
		first.Latest.URL == "" || first.Latest.PublishedAt.Year() != 2027 || first.CheckedAt.IsZero() {
		t.Fatalf("status = %+v %+v", first, first.Latest)
	}
	f.check(t) // the fake answers 304
	if got := f.Status(); !got.Available || got.Latest != first.Latest {
		t.Fatalf("after 304: %+v", got)
	}
	last := gh.requests[len(gh.requests)-1]
	if last.Header.Get("If-None-Match") != `"v1.3.0"` || last.Header.Get("User-Agent") != "Serverus-Updater/1.2.0" {
		t.Errorf("headers = %v", last.Header)
	}

	for status, code := range map[int]string{403: CodeRateLimited, 429: CodeRateLimited, 500: CodeNetwork} {
		gh.status = status
		err := f.Check(ctx)
		if got := f.Status(); Code(err) != code || got.CheckError != code || !got.Available {
			t.Errorf("%d: %v, %+v", status, err, got)
		}
	}
	gh.status = 404 // no release published
	f.check(t)
	if got := f.Status(); got.Available || got.Latest != nil || got.CheckError != "" {
		t.Errorf("404: %+v", got)
	}
}

func TestNothingNewer(t *testing.T) {
	for _, tag := range []string{"v1.2.0", "v1.0.0"} {
		f := newFixture(t, newGitHub(t, tag), false)
		f.check(t)
		if err := f.Install(ctx, notBusy); Code(err) != CodeUpToDate || f.Status().Available {
			t.Errorf("%s: %v", tag, err)
		}
	}
}

func TestOnlyHTTPSFromGitHub(t *testing.T) {
	s := New(ctx, Options{Current: "1.2.0"})
	for address, want := range map[string]bool{
		"https://github.com/jujoar/serverus/releases/download/v1.3.0/Serverus.exe": true,
		"http://github.com/x": false, "https://github.com.evil.example/x": false,
		"https://evil.example/github.com": false,
	} {
		u, err := url.Parse(address)
		if err != nil || s.opts.AllowURL(u) != want {
			t.Errorf("AllowURL(%q) != %v", address, want)
		}
	}
	plain, _ := http.NewRequest(http.MethodGet, "http://files.example/x", nil)
	if httpsOnly(plain, nil) == nil {
		t.Error("followed a redirect to plain HTTP")
	}
}

func TestUnsupported(t *testing.T) {
	f := newFixture(t, newGitHub(t, "v1.3.0"), false)
	f.status.Supported, f.opts.Supported = false, false
	f.check(t)
	if err := f.Install(ctx, notBusy); Code(err) != CodeUnsupported {
		t.Fatal(err)
	}
}

func TestRunHonoursTheToggle(t *testing.T) {
	gh := newGitHub(t, "v1.3.0")
	f := newFixture(t, gh, false)
	cancelled, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	f.Run(cancelled, func() bool { return true }) // ends before the first check
	if len(gh.requests) != 0 {
		t.Error("checked at once instead of shortly after the start")
	}
}
