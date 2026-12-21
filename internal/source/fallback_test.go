package source

import (
	"context"
	"errors"
	"testing"
	"time"
)

type mockSource struct {
	key     string
	label   string
	delay   time.Duration
	tracks  []Track
	streams map[string]Stream
	err     error
}

func (m mockSource) Key() string   { return m.key }
func (m mockSource) Label() string { return m.label }
func (m mockSource) Search(ctx context.Context, _ string, _ int) ([]Track, error) {
	if m.delay > 0 {
		select {
		case <-time.After(m.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if m.err != nil {
		return nil, m.err
	}
	return m.tracks, nil
}
func (m mockSource) Resolve(_ context.Context, rawID string) (Stream, error) {
	if st, ok := m.streams[rawID]; ok {
		return st, nil
	}
	return Stream{}, errors.New("missing stream")
}

func TestRankFallbackCandidatesPrefersOfficialStudioMatch(t *testing.T) {
	target := Track{
		ID:      "r:netease:101",
		Title:   "晴天",
		Artist:  "周杰伦",
		Seconds: 269,
	}
	candidates := []Track{
		{ID: "r:bilibili:BV1cover", Title: "晴天 吉他翻唱 cover 周杰伦", Artist: "路人甲", Source: "bilibili", Seconds: 268},
		{ID: "r:bilibili:BV1clip", Title: "晴天 周杰伦 高能片段", Artist: "剪辑号", Source: "bilibili", Seconds: 32},
		{ID: "r:bilibili:BV1live", Title: "晴天 (Live 演唱会) 周杰伦", Artist: "现场搬运", Source: "bilibili", Seconds: 271},
		{ID: "r:youtube:ytTopic", Title: "晴天", Artist: "周杰伦 - Topic", Source: "youtube", Seconds: 269},
		{ID: "r:bilibili:BV1orig", Title: "周杰伦 - 晴天 Hi-Res无损音质", Artist: "音乐馆", Source: "bilibili", Seconds: 270},
	}

	ranked := RankFallbackCandidates(target, candidates, func(k string) string {
		if k == "bilibili" {
			return "B站"
		}
		return "YouTube"
	})
	if len(ranked) < 2 {
		t.Fatalf("expected at least 2 valid candidates, got %+v", ranked)
	}
	if ranked[0].ID != "r:youtube:ytTopic" {
		t.Fatalf("expected YouTube Topic official track first, got %+v", ranked[0])
	}
	if ranked[1].ID != "r:bilibili:BV1orig" {
		t.Fatalf("expected Bilibili Hi-Res studio track second, got %+v", ranked[1])
	}
	for _, c := range ranked {
		if c.ID == "r:bilibili:BV1clip" {
			t.Fatalf("short clip should have been filtered out: %+v", c)
		}
	}
}

func TestResolveFallbackFastReturnWhenPeerSlow(t *testing.T) {
	bili := mockSource{
		key:   "bilibili",
		label: "B站",
		tracks: []Track{
			{ID: "r:bilibili:BV1good", Title: "夜曲 - 周杰伦 无损原版", Artist: "周杰伦", Source: "bilibili", Seconds: 226},
		},
		streams: map[string]Stream{
			"BV1good": {URL: "https://cdn.bili.example/good.m4a", Ext: "m4a", Quality: "192k AAC", Duration: 226},
		},
	}
	ytSlow := mockSource{
		key:   "youtube",
		label: "YouTube",
		delay: 5 * time.Second,
		err:   errors.New("unreachable"),
	}
	reg := NewRegistry(bili, ytSlow)
	target := Track{ID: "r:netease:202", Title: "夜曲", Artist: "周杰伦", Seconds: 226}

	start := time.Now()
	st, matched, ok := reg.ResolveFallback(context.Background(), target, "netease", "")
	elapsed := time.Since(start)
	if !ok || matched.ID != "r:bilibili:BV1good" || st.URL != "https://cdn.bili.example/good.m4a" {
		t.Fatalf("unexpected fallback result: ok=%v matched=%+v stream=%+v", ok, matched, st)
	}
	if st.Quality != "B站代播 · 192k AAC" || st.Trial {
		t.Fatalf("unexpected quality/trial: %+v", st)
	}
	if elapsed > 2500*time.Millisecond {
		t.Fatalf("expected fast grace-window return, took %v", elapsed)
	}
}

func TestDetectVersionAndStreamCanCache(t *testing.T) {
	cases := []struct {
		title string
		want  string
	}{
		{"晴天 - 周杰伦 官方无损", ""},
		{"晴天 (2024演唱会 Live)", "Live"},
		{"晴天 吉他翻唱 Cover", "翻唱"},
		{"晴天 伴奏版 Instrumental", "伴奏"},
		{"晴天 DJ Remix", "Remix"},
	}
	for _, tc := range cases {
		if got := DetectVersion(tc.title); got != tc.want {
			t.Errorf("DetectVersion(%q) = %q, want %q", tc.title, got, tc.want)
		}
	}

	if (Stream{Trial: true}).CanCache() {
		t.Fatal("trial stream must not be cacheable")
	}
	if (Stream{NoCache: true}).CanCache() {
		t.Fatal("NoCache stream must not be cacheable")
	}
	if !(Stream{URL: "https://cdn.example/full.mp3"}).CanCache() {
		t.Fatal("normal full stream should be cacheable")
	}
}
