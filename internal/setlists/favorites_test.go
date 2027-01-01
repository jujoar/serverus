package setlists

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"serverus/internal/yarg"
)

// Whatever asks for it, favorites.json is neither written nor taken away.
func TestFavoritesAreNeverWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Favorites.JSON")
	kept := []byte(`{"Name":"Favorites","Id":"x","SongHashes":[]}`)
	if err := os.WriteFile(path, kept, 0o644); err != nil {
		t.Fatal(err)
	}
	readable := func(data []byte) bool {
		_, err := yarg.Parse(data)
		return err == nil
	}
	if err := writeFile(path, []byte("new"), readable); !errors.Is(err, errFavorites) {
		t.Errorf("write: %v", err)
	}
	if err := retire(path, func([]byte) bool { return true }); err != nil {
		t.Errorf("retire: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != string(kept) {
		t.Errorf("%s %v", got, err)
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 1 {
		t.Errorf("left behind: %v", entries)
	}
}
