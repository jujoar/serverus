package sheets

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type rewrite struct{ to string }

func (r rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("X-Host", req.URL.Host)
	clone.URL.Scheme, clone.URL.Host = "http", r.to
	res, err := http.DefaultTransport.RoundTrip(clone)
	if res != nil {
		res.Request = req // redirects are judged against the address asked for
	}
	return res, err
}

func TestFetch(t *testing.T) {
	var answer http.HandlerFunc
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { answer(w, r) }))
	defer server.Close()
	client := &http.Client{Transport: rewrite{server.Listener.Addr().String()}, CheckRedirect: checkRedirect}
	ref, _ := Source(linked)
	get := func(h http.HandlerFunc) (string, string, error) {
		answer = h
		data, name, err := Fetch(context.Background(), client, ref)
		return string(data), name, err
	}

	data, name, err := get(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Host") == "docs.google.com" {
			http.Redirect(w, r, "https://doc-1-sheets.googleusercontent.com/export", http.StatusTemporaryRedirect)
			return
		}
		w.Header().Set("Content-Disposition", `attachment; filename="Performance Mode Videos.xlsx"`)
		w.Write([]byte("workbook"))
	})
	if err != nil || data != "workbook" || name != "Performance Mode Videos" {
		t.Fatalf("Fetch = %q %q %v", data, name, err)
	}
	for label, h := range map[string]http.HandlerFunc{
		"sign-in": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://accounts.google.com/login", http.StatusFound)
		},
		"page": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte("<html>"))
		},
		"gone": func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) },
	} {
		if _, _, err := get(h); !errors.Is(err, ErrPrivate) {
			t.Errorf("%s: %v, want ErrPrivate", label, err)
		}
	}
	_, _, err = get(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://evil.example/x", http.StatusFound)
	})
	if !errors.Is(err, ErrFetch) {
		t.Errorf("a redirect out of Google: %v", err)
	}
}
