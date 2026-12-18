package state

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestSaveReloadLocalState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s, err := Read(path)
	if err != nil || len(s.Prefs) != 0 {
		t.Fatalf("initial read: %+v, %v", s, err)
	}
	value := Local{Prefs: json.RawMessage(`{"likes":["r:netease:1"]}`)}
	if err := Write(path, value); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil || string(value.Prefs) != string(got.Prefs) {
		t.Fatalf("loaded: %+v, %v", got, err)
	}
	if ValidPrefs(json.RawMessage("[]")) {
		t.Fatal("array should not be valid prefs")
	}
}
