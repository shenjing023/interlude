// Package source defines a pluggable multi-source audio search and stream
// resolution registry so adding a new platform does not require modifying core
// playback or search orchestration.
package source

import (
	"context"
	"strings"
	"time"
)

// Track is the normalized track model returned by any AudioSource.
type Track struct {
	ID       string // namespaced ID: "r:<source>:<rawID>"
	Title    string
	Artist   string
	Note     string
	Source   string
	Version  string // optional version cue such as "Live", "翻唱", "伴奏", "Remix"
	CoverURL string
	Seconds  int
	Playable bool
	VIP      bool
}

// Stream is a resolved playable audio stream for a track.
type Stream struct {
	URL      string
	Ext      string
	Quality  string
	Headers  map[string]string
	Duration int
	TTL      time.Duration
	Trial    bool
	NoCache  bool
}

// CanCache reports whether the resolved stream is eligible for offline disk caching.
func (s Stream) CanCache() bool {
	return !s.Trial && !s.NoCache
}

// LyricLine is a timestamped lyric line (Time < 0 when untimed).
type LyricLine struct {
	Time float64
	Text string
}

// AudioSource represents a pluggable music source (e.g. NetEase, Bilibili, YouTube).
type AudioSource interface {
	Key() string
	Label() string
	Search(ctx context.Context, query string, limit int) ([]Track, error)
	Resolve(ctx context.Context, rawID string) (Stream, error)
}

// LyricProvider is an optional capability for sources that provide timed lyrics.
type LyricProvider interface {
	Lyrics(ctx context.Context, rawID string) ([]LyricLine, error)
}

// Registry manages registered audio sources in deterministic order.
type Registry struct {
	order []string
	byKey map[string]AudioSource
}

// NewRegistry creates a registry with the given audio sources.
func NewRegistry(sources ...AudioSource) *Registry {
	r := &Registry{
		order: make([]string, 0, len(sources)),
		byKey: make(map[string]AudioSource, len(sources)),
	}
	for _, s := range sources {
		if s == nil {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(s.Key()))
		if k == "" {
			continue
		}
		if _, exists := r.byKey[k]; !exists {
			r.order = append(r.order, k)
		}
		r.byKey[k] = s
	}
	return r
}

// Keys returns all registered source keys in registration order.
func (r *Registry) Keys() []string {
	if r == nil {
		return nil
	}
	out := make([]string, len(r.order))
	copy(out, r.order)
	return out
}

// Get returns the AudioSource for key, if registered.
func (r *Registry) Get(key string) (AudioSource, bool) {
	if r == nil {
		return nil, false
	}
	s, ok := r.byKey[strings.ToLower(strings.TrimSpace(key))]
	return s, ok
}

// Label returns the human-readable display name for key.
func (r *Registry) Label(key string) string {
	if s, ok := r.Get(key); ok {
		return s.Label()
	}
	return key
}

// NormalizeFilter returns "all" unless raw matches a registered source key.
func (r *Registry) NormalizeFilter(raw string) string {
	k := strings.ToLower(strings.TrimSpace(raw))
	if k == "all" || k == "" {
		return "all"
	}
	if _, ok := r.Get(k); ok {
		return k
	}
	return "all"
}

// Targets resolves a filter ("all" or a specific source key) into concrete sources.
func (r *Registry) Targets(filter string) []AudioSource {
	if r == nil {
		return nil
	}
	f := r.NormalizeFilter(filter)
	if f != "all" {
		if s, ok := r.Get(f); ok {
			return []AudioSource{s}
		}
		return nil
	}
	out := make([]AudioSource, 0, len(r.order))
	for _, k := range r.order {
		out = append(out, r.byKey[k])
	}
	return out
}

// FormatID builds a namespaced track ID ("r:<source>:<rawID>").
func FormatID(sourceKey, rawID string) string {
	return "r:" + sourceKey + ":" + rawID
}

// ParseID extracts the source key and raw track ID from a namespaced ID.
func ParseID(id string) (sourceKey, rawID string, ok bool) {
	rest, has := strings.CutPrefix(id, "r:")
	if !has {
		return "", "", false
	}
	sourceKey, rawID, ok = strings.Cut(rest, ":")
	if !ok || sourceKey == "" || rawID == "" {
		return "", "", false
	}
	return sourceKey, rawID, true
}
