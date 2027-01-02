package mega

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"serverus/internal/visuals/mega/megatest"
	"serverus/internal/visuals/remote"
)

// rewriteTo sends every request to a local server. No test reaches the network.
type rewriteTo struct{ addr string }

func (t rewriteTo) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme, clone.URL.Host = "http", t.addr
	return http.DefaultTransport.RoundTrip(clone)
}

func setup(t *testing.T) (*megatest.Fake, *Client) {
	t.Helper()
	fake := megatest.New()
	web := httptest.NewServer(fake)
	t.Cleanup(web.Close)
	return fake, &Client{Transport: rewriteTo{web.Listener.Addr().String()}, Wait: time.Millisecond}
}

func TestParse(t *testing.T) {
	fileKey := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" // 32 bytes
	folderKey := "AAAAAAAAAAAAAAAAAAAAAA"                    // 16 bytes
	for raw, want := range map[string]Link{
		"https://mega.nz/file/abcd1234#" + fileKey:                            {ID: "abcd1234"},
		"https://mega.nz/#!abcd1234!" + fileKey:                               {ID: "abcd1234"},
		"https://mega.co.nz/#F!abcd1234!" + folderKey:                         {ID: "abcd1234", Folder: true},
		"https://mega.nz/folder/abcd1234#" + folderKey:                        {ID: "abcd1234", Folder: true},
		"https://mega.nz/folder/abcd1234#" + folderKey + "/folder/sub12":      {ID: "abcd1234", Folder: true},
		"https://www.mega.nz/folder/abcd1234#" + folderKey + "/file/one12345": {ID: "abcd1234", Folder: true, File: "one12345"},
		"https://mega.nz/folder/abcd1234#" + folderKey + "/folder/sub12345":   {ID: "abcd1234", Folder: true, Sub: "sub12345"},
	} {
		got, ok := Parse(raw)
		if !ok || got.ID != want.ID || got.Folder != want.Folder || got.File != want.File || got.Sub != want.Sub {
			t.Errorf("Parse(%s) = %+v %v", raw, got, ok)
		}
	}
	for _, raw := range []string{"https://mega.nz/file/abcd1234", "https://mega.nz/file/abcd1234#short",
		"https://mega.nz.example.org/file/abcd1234#" + fileKey, "https://mega.nz/file/abcd1234#" + folderKey, "mega.nz"} {
		if link, ok := Parse(raw); ok {
			t.Errorf("Parse(%s) = %+v, want none", raw, link)
		}
	}
}

// The key of a file: its AES key is the two halves folded together, and the
// counter starts with bytes 16 to 24.
func TestFileKeys(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	aesKey, counter := fileKeys(key)
	if !bytes.Equal(aesKey, bytes.Repeat([]byte{16}, 16)) {
		t.Errorf("key = %x", aesKey)
	}
	if want := append([]byte{16, 17, 18, 19, 20, 21, 22, 23}, make([]byte, 8)...); !bytes.Equal(counter, want) {
		t.Errorf("counter = %x", counter)
	}
}

func TestFileDownload(t *testing.T) {
	fake, client := setup(t)
	content := bytes.Repeat([]byte("a video of many blocks. "), 5000)
	link, ok := Parse(fake.AddFile("file0001", "Big Pack.zip", content))
	if !ok {
		t.Fatal("no link")
	}
	file, err := client.Open(context.Background(), link)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Body.Close()
	got, err := io.ReadAll(file.Body)
	if err != nil || file.Name != "Big Pack.zip" || file.Size != int64(len(content)) || !bytes.Equal(got, content) {
		t.Fatalf("file = %q %d, %d bytes, %v", file.Name, file.Size, len(got), err)
	}
	wrong := link
	wrong.Key = bytes.Repeat([]byte{1}, 32)
	if _, err := client.Open(context.Background(), wrong); !errors.Is(err, ErrKey) {
		t.Errorf("a wrong key = %v", err)
	}
}

func TestTruncatedBody(t *testing.T) {
	body, err := newDecrypted(io.NopCloser(bytes.NewReader([]byte("abc"))), make([]byte, 32), 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(body); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("a body cut short = %v", err)
	}
}

func TestQuotaAndErrors(t *testing.T) {
	fake, client := setup(t)
	link, _ := Parse(fake.AddFile("file0001", "a.mp4", []byte("x")))
	fake.Quota = true // HTTP 509 from the storage
	if _, err := client.Open(context.Background(), link); !errors.Is(err, ErrQuota) {
		t.Errorf("509 = %v", err)
	}
	fake.Quota = false
	for code, want := range map[int]error{-18: ErrQuota, -17: ErrQuota, -9: remote.ErrGone, -16: remote.ErrGone, -3: ErrAPI} {
		fake.Code = code
		if _, err := client.Open(context.Background(), link); !errors.Is(err, want) {
			t.Errorf("error %d = %v, want %v", code, err, want)
		}
	}
}

func TestOnlyMEGAStorage(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://gfs270n1.userstorage.mega.co.nz/dl/x": true,
		"http://gfs270n1.userstorage.mega.co.nz/dl/x":  false,
		"https://mega.co.nz.example.org/dl/x":          false,
		"https://127.0.0.1/dl/x":                       false,
	} {
		if storage(raw) != want {
			t.Errorf("storage(%s) = %v", raw, !want)
		}
	}
}

func TestFolder(t *testing.T) {
	fake, client := setup(t)
	link, _ := Parse(fake.AddFolder("fold0001", "Singles", []megatest.Node{
		{Handle: "dir00001", Name: "Main Setlist"},
		{Handle: "dir00002", Parent: "dir00001", Name: "Fire"},
		{Handle: "vid00001", Parent: "dir00002", Name: "video.webm", Content: []byte("the video")},
	}))
	folder, err := client.Folder(context.Background(), link)
	if err != nil {
		t.Fatal(err)
	}
	found, err := remote.FindFiles(context.Background(), folder)
	if err != nil || folder.Root().Name != "Singles" || len(found) != 1 || found[0].Folder != "Fire" || found[0].Size != 9 {
		t.Fatalf("files = %+v, root %+v, %v", found, folder.Root(), err)
	}
	body, _, err := folder.Open(context.Background(), found[0].Node)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := io.ReadAll(body); string(got) != "the video" {
		t.Errorf("content = %q", got)
	}
	link.Sub = "dir00002"
	if sub, err := client.Folder(context.Background(), link); err != nil || sub.Root().Name != "Fire" {
		t.Errorf("a folder inside = %v", err)
	}
	wrong := link
	wrong.Key = bytes.Repeat([]byte{1}, 16)
	if _, err := client.Folder(context.Background(), wrong); !errors.Is(err, ErrKey) {
		t.Errorf("a wrong folder key = %v", err)
	}
}
