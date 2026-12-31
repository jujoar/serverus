package syncer_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"serverus/internal/recycle"
)

// fakeBin stands in for the Recycle Bin, which tests must leave alone.
type fakeBin struct {
	mu    sync.Mutex
	dir   string
	items map[string]string // original path to where it is kept
}

var bin = &fakeBin{items: map[string]string{}}

func (b *fakeBin) move(path string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	slot, err := os.MkdirTemp(b.dir, "item-*")
	if err != nil {
		return err
	}
	kept := filepath.Join(slot, filepath.Base(path))
	b.items[path] = kept
	return os.Rename(path, kept)
}

// restore puts an item back where it was, as Windows' "Restore" does.
func (b *fakeBin) restore(t *testing.T, path string) {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	kept, ok := b.items[path]
	if !ok {
		t.Fatalf("%s is not in the bin", path)
	}
	delete(b.items, path)
	if err := os.Rename(kept, path); err != nil {
		t.Fatal(err)
	}
}

func (b *fakeBin) holds(path string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.items[path]
	return ok
}

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "serverus-test-bin-*")
	if err != nil {
		panic(err)
	}
	bin.dir = dir
	recycle.Trash = bin.move
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
