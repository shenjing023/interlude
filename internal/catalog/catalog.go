// Package catalog defines original, offline demonstration recordings.
package catalog

import (
	cryptorand "crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"math/big"
	"slices"
	"time"
)

type Style string

const (
	Sun    Style = "sun"
	Rewind Style = "back"
	Orbit  Style = "orbit"
	Radio  Style = "radio"
	Coast  Style = "coast"
	Moon   Style = "moon"
	Tape   Style = "catape"
)

type Track struct {
	Title, Artist, Asset string
	Seconds              int
}

func (t Track) Duration() time.Duration { return time.Duration(t.Seconds) * time.Second }

type Theme struct {
	Key              Style
	Name, Background string
	Order            []int
	Tracks           []Track
}

//go:embed demos.json
var demos []byte
var themes = mustUnmarshal(demos)

func mustUnmarshal(raw []byte) []Theme {
	var list []Theme
	if err := json.Unmarshal(raw, &list); err != nil {
		panic(fmt.Sprintf("invalid Interlude demo catalog: %v", err))
	}
	return list
}
func copyTheme(t Theme) Theme {
	t.Tracks, t.Order = slices.Clone(t.Tracks), slices.Clone(t.Order)
	return t
}
func All() []Theme {
	copied := make([]Theme, 0, len(themes))
	for _, t := range themes {
		copied = append(copied, copyTheme(t))
	}
	return copied
}
func ThemeFor(k Style) (Theme, bool) {
	for _, t := range themes {
		if t.Key == k {
			return copyTheme(t), true
		}
	}
	return Theme{}, false
}
func (t Theme) Track(index int) (Track, bool) {
	if index < 0 || index >= len(t.Tracks) {
		return Track{}, false
	}
	return t.Tracks[index], true
}
func (t Theme) Step(index, direction int) int {
	if len(t.Order) == 0 {
		return 0
	}
	n := slices.Index(t.Order, index)
	if n < 0 {
		return t.Order[0]
	}
	return t.Order[(n+direction%len(t.Order)+len(t.Order))%len(t.Order)]
}

// Pick gives each eligible theme an equal chance. It runs once per cold start.
func Pick(previous Style) (Theme, error) {
	pool := slices.DeleteFunc(All(), func(t Theme) bool { return t.Key == previous })
	n, err := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(len(pool))))
	if err != nil {
		return Theme{}, err
	}
	return pool[n.Int64()], nil
}
