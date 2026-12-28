package mesh

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestIDs(t *testing.T) {
	v4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := map[string]bool{}
	for range 1000 {
		id := NewUUID()
		if !v4.MatchString(id) || seen[id] {
			t.Fatalf("bad or repeated UUID %q", id)
		}
		seen[id] = true
	}
	a, b := NewNetworkKey(), NewNetworkKey()
	if key, err := DecodeKey(a); err != nil || len(key) != KeySize || a == b {
		t.Errorf("keys %q %q: %v", a, b, err)
	}
}

func TestJoinCode(t *testing.T) {
	want := JoinCode{NetworkID: NewUUID(), NetworkName: "Salón", NetworkKey: NewNetworkKey()}
	code := want.Encode()
	if got, err := Decode("  " + code + "\n"); err != nil || got != want || !strings.HasPrefix(code, "svrs1_") {
		t.Fatalf("round trip = %+v, %v", got, err)
	}

	short, noID, noName, noKey := want, want, want, want
	short.NetworkKey = base64.RawURLEncoding.EncodeToString(make([]byte, 16))
	noID.NetworkID, noName.NetworkName, noKey.NetworkKey = "", "", ""
	for _, raw := range []string{
		"", "svrs1_", "svrs1_!!!", strings.TrimPrefix(code, "svrs1_"), "svrs2_" + code[6:],
		"svrs1_" + base64.RawURLEncoding.EncodeToString([]byte("not json")),
		code[:len(code)-4], short.Encode(), noID.Encode(), noName.Encode(), noKey.Encode(),
	} {
		if _, err := Decode(raw); !errors.Is(err, ErrInvalidJoinCode) {
			t.Errorf("Decode(%q) = %v", raw, err)
		}
	}
}

func TestSignAndVerify(t *testing.T) {
	key, _ := DecodeKey(NewNetworkKey())
	other, _ := DecodeKey(NewNetworkKey())
	now := time.Unix(1_800_000_000, 0)
	body := []byte(`{"a":1}`)
	sign := func() *testRequest {
		req := httptest.NewRequest("POST", "/api/mesh/x", nil)
		SignRequest(req, "net", "node", key, body, now)
		return &testRequest{req: req, network: "net", key: key, body: body, now: now}
	}

	for name, tt := range map[string]struct {
		change func(*testRequest)
		want   error
	}{
		"valid":            {func(*testRequest) {}, nil},
		"skew at limit":    {func(r *testRequest) { r.now = now.Add(MaxClockSkew) }, nil},
		"tampered body":    {func(r *testRequest) { r.body = []byte(`{"a":2}`) }, ErrBadSignature},
		"tampered path":    {func(r *testRequest) { r.req.URL.Path = "/api/mesh/y" }, ErrBadSignature},
		"added query":      {func(r *testRequest) { r.req.URL.RawQuery = "since=0" }, ErrBadSignature},
		"tampered nonce":   {func(r *testRequest) { r.req.Header.Set(HeaderNonce, "x") }, ErrBadSignature},
		"long nonce":       {func(r *testRequest) { r.req.Header.Set(HeaderNonce, strings.Repeat("x", 65)) }, ErrMissingHeader},
		"missing nonce":    {func(r *testRequest) { r.req.Header.Del(HeaderNonce) }, ErrMissingHeader},
		"tampered method":  {func(r *testRequest) { r.req.Method = "DELETE" }, ErrBadSignature},
		"tampered node":    {func(r *testRequest) { r.req.Header.Set(HeaderNode, "evil") }, ErrBadSignature},
		"wrong key":        {func(r *testRequest) { r.key = other }, ErrBadSignature},
		"no key":           {func(r *testRequest) { r.key = nil }, ErrBadSignature},
		"not hex":          {func(r *testRequest) { r.req.Header.Set(HeaderSignature, "zz") }, ErrBadSignature},
		"wrong network":    {func(r *testRequest) { r.network = "other" }, ErrWrongNetwork},
		"no local network": {func(r *testRequest) { r.network = "" }, ErrWrongNetwork},
		"expired":          {func(r *testRequest) { r.now = now.Add(MaxClockSkew + time.Second) }, ErrExpired},
		"from the future":  {func(r *testRequest) { r.now = now.Add(-MaxClockSkew - time.Second) }, ErrExpired},
		"bad timestamp":    {func(r *testRequest) { r.req.Header.Set(HeaderTimestamp, "now") }, ErrExpired},
		"missing header":   {func(r *testRequest) { r.req.Header.Del(HeaderSignature) }, ErrMissingHeader},
	} {
		r := sign()
		tt.change(r)
		node, err := VerifyRequest(r.req, r.network, r.key, r.body, r.now)
		if !errors.Is(err, tt.want) || (tt.want == nil) != (node == "node") {
			t.Errorf("%s: node=%q err=%v, want %v", name, node, err, tt.want)
		}
	}
}

type testRequest struct {
	req       *http.Request
	network   string
	key, body []byte
	now       time.Time
}
