package server

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"serverus/internal/mesh"
)

// A key other than the committed one never reaches an admin.
func TestJoinCommitmentMismatch(t *testing.T) {
	a := newTestNode(t, nil)
	admin := decode[setupResult](t, send(a, "POST", create, "", setupBody(t, nil)), 200).Token
	a.restart(t)

	newKey := func() []byte {
		key, err := mesh.NewEphemeralKeyPair()
		if err != nil {
			t.Fatal(err)
		}
		return key.PublicKey().Bytes()
	}
	committed := newKey()
	hash, nonce, err := mesh.NewCommitment(committed)
	if err != nil {
		t.Fatal(err)
	}
	post := func(url string, body any) int {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		return send(a, "POST", url, "", string(data)).Code
	}
	id := mesh.NewUUID()
	commit := joinRequestBody{RequestID: id, NodeName: "Deck", SyncMode: "read_only", Commitment: hash}
	if code := post(joinRequests, commit); code != 202 {
		t.Fatalf("commit = %d", code)
	}
	unseen := func() {
		t.Helper()
		list := decode[pendingJoins](t, send(a, "GET", joinRequests, admin, ""), 200).Requests
		if len(list) != 0 || len(readInbox(t, a, admin).Notifications) != 0 {
			t.Errorf("admin can see %+v", list)
		}
	}
	unseen()
	wantStatus(t, send(a, "POST", joinRequests+"/"+id+"/approve", admin, ""), 404)
	wantStatus(t, send(a, "DELETE", joinRequests+"/"+id, "", ""), 403)

	reveal := joinRequests + "/" + id + "/reveal"
	if code := post(reveal, joinReveal{PubKey: newKey(), CommitmentNonce: nonce}); code != 403 {
		t.Errorf("swapped key = %d", code)
	}
	// One try only.
	if code := post(reveal, joinReveal{PubKey: committed, CommitmentNonce: nonce}); code != 404 {
		t.Errorf("second reveal = %d", code)
	}
	unseen()
}

func TestCancelJoinRequest(t *testing.T) {
	a, b, admin, _ := startPairing(t, t.TempDir(), t.TempDir())
	pending := func() []inboundJoin {
		return decode[pendingJoins](t, send(a, "GET", joinRequests, admin, ""), 200).Requests
	}
	url := joinRequests + "/" + pending()[0].ID
	for _, token := range []string{"", "guess"} {
		req := httptest.NewRequest("DELETE", url, nil)
		req.Header.Set(cancelHeader, token)
		rec := httptest.NewRecorder()
		a.ServeHTTP(rec, req)
		wantStatus(t, rec, 403)
	}
	if len(pending()) != 1 {
		t.Fatal("a stranger cancelled the request")
	}
	wantStatus(t, send(b, "POST", "/api/setup/request-join/cancel", "", "{}"), 200)
	if list := pending(); len(list) != 0 {
		t.Errorf("still pending: %+v", list)
	}
	if got := decode[tabCounts](t, send(a, "GET", "/api/notifications", admin, ""), 200); got.Tabs.Network != 0 {
		t.Errorf("tabs = %+v", got.Tabs)
	}
	wantStatus(t, send(b, "GET", joinStatus, "", ""), 404)
}
