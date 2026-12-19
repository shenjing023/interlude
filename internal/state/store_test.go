package state

import (
	"encoding/json"
	"errors"
	"fmt"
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

func TestLargeLikesPrefsExceed200Tracks(t *testing.T) {
	type savedTrack struct {
		ID     string `json:"id"`
		Title  string `json:"title"`
		Artist string `json:"artist"`
		Album  string `json:"album"`
	}
	likes := make([]string, 0, 400)
	saved := make(map[string]savedTrack, 400)
	for i := 1; i <= 400; i++ {
		id := fmt.Sprintf("r:netease:%d", 100000+i)
		likes = append(likes, id)
		saved[id] = savedTrack{
			ID:     id,
			Title:  fmt.Sprintf("我喜欢的歌曲 %03d", i),
			Artist: "测试歌手",
			Album:  "测试专辑",
		}
	}
	raw, err := json.Marshal(map[string]any{
		"likes": likes,
		"saved": saved,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) <= 32<<10 {
		t.Fatalf("expected test payload > 32 KiB to verify raised MaxPrefs, got %d bytes", len(raw))
	}
	if !ValidPrefs(raw) {
		t.Fatalf("ValidPrefs rejected %d-byte likes payload (MaxPrefs=%d)", len(raw), MaxPrefs)
	}
	path := filepath.Join(t.TempDir(), "large-likes.json")
	if err := Write(path, Local{Prefs: raw}); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	got, existed, err := ReadFile(path)
	if !existed || err != nil {
		t.Fatalf("ReadFile failed: existed=%v err=%v", existed, err)
	}
	if string(got.Prefs) != string(raw) {
		t.Fatal("round-tripped large likes payload mismatch")
	}
}
