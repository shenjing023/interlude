// Package state persists app-local demo preferences, never account credentials.
package state

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/shenjing023/interlude/internal/catalog"
)

const MaxPrefs = 32 << 10

type Local struct {
	LastTheme catalog.Style   `json:"lastTheme,omitempty"`
	Prefs     json.RawMessage `json:"preferences,omitempty"`
}

func Read(file string) (Local, error) {
	var s Local
	f, err := os.Open(file)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxPrefs*2+1))
	if err != nil {
		return Local{}, err
	}
	if len(data) > MaxPrefs*2 {
		return Local{}, errors.New("preferences file too large")
	}
	if err = json.Unmarshal(data, &s); err != nil {
		return Local{}, err
	}
	if len(s.Prefs) != 0 && !ValidPrefs(s.Prefs) {
		s.Prefs = nil
	}
	return s, nil
}
func ValidPrefs(raw json.RawMessage) bool {
	return len(raw) > 1 && len(raw) <= MaxPrefs && raw[0] == '{' && json.Valid(raw)
}
func Write(file string, data Local) error {
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(file), ".interlude-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}
