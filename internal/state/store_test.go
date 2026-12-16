package state

import (
	"encoding/json"
	"github.com/shenjing023/interlude/internal/catalog"
	"path/filepath"
	"testing"
)

func TestSaveReloadLocalState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s, err := Read(path)
	if err != nil || s.LastTheme != "" {
		t.Fatalf("initial read: %+v, %v", s, err)
	}
	value := Local{LastTheme: catalog.Moon, Prefs: json.RawMessage("{\"moon\":{\"liked\":[1]}}")}
	if err := Write(path, value); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil || value.LastTheme != got.LastTheme || string(value.Prefs) != string(got.Prefs) {
		t.Fatalf("loaded: %+v, %v", got, err)
	}
	value.LastTheme = catalog.Sun
	if err := Write(path, value); err != nil {
		t.Fatal(err)
	}
	got, err = Read(path)
	if err != nil || got.LastTheme != catalog.Sun || ValidPrefs(json.RawMessage("[]")) {
		t.Fatalf("updated: %+v, %v", got, err)
	}
}
