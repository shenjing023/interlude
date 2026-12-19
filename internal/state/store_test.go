package state

import (
	"encoding/json"
	"errors"
	"os"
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

func TestReadFileDistinguishesMissingVsCorrupted(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	if _, existed, err := ReadFile(missing); existed || err != nil {
		t.Fatalf("missing file: existed=%v err=%v", existed, err)
	}

	corrupted := filepath.Join(dir, "corrupted.json")
	rawCorrupted := []byte("{bad json")
	if err := Write(corrupted, Local{Prefs: json.RawMessage(`{"likes":["a"]}`)}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(corrupted, rawCorrupted, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, existed, err := ReadFile(corrupted); !existed || err == nil {
		t.Fatalf("corrupted file should report existed=true and error: existed=%v err=%v", existed, err)
	}
	after, err := os.ReadFile(corrupted)
	if err != nil || string(after) != string(rawCorrupted) {
		t.Fatalf("corrupted file was modified: %q vs %q (err=%v)", after, rawCorrupted, err)
	}

	badPrefs := filepath.Join(dir, "bad-prefs.json")
	if err := os.WriteFile(badPrefs, []byte(`{"preferences":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, existed, err := ReadFile(badPrefs); !existed || !errors.Is(err, ErrInvalidPrefs) {
		t.Fatalf("invalid prefs payload should fail with ErrInvalidPrefs: existed=%v err=%v", existed, err)
	}
}
