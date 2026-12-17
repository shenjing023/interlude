package localmedia

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUnreadableIndexPreservesExistingAudio(t *testing.T) {
	dir := t.TempDir()
	l, err := Open(dir)
	if err != nil || l.ReadOnly() {
		t.Fatalf("missing index must permit first use: %v", err)
	}
	asset := filepath.Join("testdata", "sine-and-bars.mp4")
	track, err := l.Import(asset, "Original.mp4", true)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(l.Path(track))
	if err != nil {
		t.Fatal(err)
	}
	index := filepath.Join(dir, "songs.json")
	original, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{original[:len(original)-4], append(bytes.Clone(original), []byte(" trailing")...), bytes.Repeat([]byte(" "), maxIndex+1)} {
		if err = os.WriteFile(index, bad, 0600); err != nil {
			t.Fatal(err)
		}
		blocked, err := Open(dir)
		if !errors.Is(err, ErrLibraryReadOnly) || !blocked.ReadOnly() {
			t.Fatalf("unreadable index must be protected: %v", err)
		}
		checks := []error{blocked.Like(track.ID), blocked.Remove(track.ID)}
		_, err = blocked.Clone().Import(asset, "New.mp4", true)
		checks = append(checks, err)
		for _, e := range checks {
			if !errors.Is(e, ErrLibraryReadOnly) {
				t.Fatalf("mutation allowed: %v", e)
			}
		}
		if got, err := os.ReadFile(index); err != nil || !bytes.Equal(got, bad) {
			t.Fatal("damaged index was overwritten")
		}
		if got, err := os.ReadFile(l.Path(track)); err != nil || !bytes.Equal(got, before) {
			t.Fatal("original media file changed")
		}
	}
	if err = os.WriteFile(index, original, 0600); err != nil {
		t.Fatal(err)
	}
	restored, err := Open(dir)
	if err != nil || restored.ReadOnly() || len(restored.Songs) != 1 {
		t.Fatalf("restored index could not be opened: %v", err)
	}
}
