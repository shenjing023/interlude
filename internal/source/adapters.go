package source

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/shenjing023/interlude/internal/bilibili"
	"github.com/shenjing023/interlude/internal/netease"
	"github.com/shenjing023/interlude/internal/youtube"
)

type neteaseSessionContextKey struct{}

// WithNetEaseSession binds a fixed NetEase session snapshot to ctx so
// background operations never observe a later logout or account switch.
func WithNetEaseSession(ctx context.Context, sess netease.Session) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, neteaseSessionContextKey{}, sess)
}

// NetEaseSessionFromContext extracts a pinned NetEase session snapshot from ctx.
func NetEaseSessionFromContext(ctx context.Context) (netease.Session, bool) {
	if ctx == nil {
		return netease.Session{}, false
	}
	sess, ok := ctx.Value(neteaseSessionContextKey{}).(netease.Session)
	return sess, ok
}

// NetEaseAdapter adapts *netease.Client to AudioSource and LyricProvider.
type NetEaseAdapter struct {
	Client  *netease.Client
	Session func() netease.Session
}

func (a NetEaseAdapter) Key() string   { return "netease" }
func (a NetEaseAdapter) Label() string { return "网易云" }

func (a NetEaseAdapter) session(ctx context.Context) netease.Session {
	if sess, ok := NetEaseSessionFromContext(ctx); ok {
		return sess
	}
	if a.Session != nil {
		return a.Session()
	}
	return netease.Session{}
}

func (a NetEaseAdapter) Search(ctx context.Context, query string, limit int) ([]Track, error) {
	if a.Client == nil {
		return nil, errors.New("网易云客户端未初始化")
	}
	tracks, err := a.Client.SearchSongs(ctx, a.session(ctx), query, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Track, 0, len(tracks))
	for _, t := range tracks {
		note := "网易云音乐"
		if album := strings.TrimSpace(t.Album); album != "" {
			note = "网易云 · " + album
		}
		out = append(out, Track{
			ID:       FormatID(a.Key(), t.ID),
			Title:    t.Title,
			Artist:   t.Artist,
			Note:     note,
			Source:   a.Key(),
			CoverURL: t.CoverURL,
			Seconds:  t.Duration,
			Playable: !t.Unavailable,
			VIP:      t.VIP,
		})
	}
	return out, nil
}

func neteaseQualityLabel(level, ext string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "jymaster":
		return "母带"
	case "jyeffect", "sky":
		return "环绕"
	case "hires":
		return "Hi-Res"
	case "lossless":
		return "SQ 无损"
	case "exhigh":
		return "HQ 320k"
	case "higher":
		return "192k"
	case "standard":
		return "标准"
	}
	if strings.EqualFold(strings.TrimSpace(ext), "flac") {
		return "无损"
	}
	return ""
}

func (a NetEaseAdapter) Resolve(ctx context.Context, rawID string) (Stream, error) {
	if a.Client == nil {
		return Stream{}, errors.New("网易云客户端未初始化")
	}
	st, err := a.Client.SongURL(ctx, a.session(ctx), rawID, "jymaster")
	if err != nil {
		return Stream{}, err
	}
	return Stream{
		URL:      st.URL,
		Ext:      st.Type,
		Quality:  neteaseQualityLabel(st.Level, st.Type),
		Duration: st.Duration,
		TTL:      15 * time.Minute,
		Trial:    st.Trial,
	}, nil
}

func (a NetEaseAdapter) Lyrics(ctx context.Context, rawID string) ([]LyricLine, error) {
	if a.Client == nil {
		return nil, errors.New("网易云客户端未初始化")
	}
	lines, err := a.Client.SongTimedLyrics(ctx, a.session(ctx), rawID)
	if err != nil {
		return nil, err
	}
	out := make([]LyricLine, 0, len(lines))
	for _, l := range lines {
		out = append(out, LyricLine{Time: l.TimeSec, Text: l.Text})
	}
	return out, nil
}

// BilibiliAdapter adapts *bilibili.Client to AudioSource.
type BilibiliAdapter struct {
	Client *bilibili.Client
}

func (a BilibiliAdapter) Key() string   { return "bilibili" }
func (a BilibiliAdapter) Label() string { return "B站" }

func (a BilibiliAdapter) Search(ctx context.Context, query string, limit int) ([]Track, error) {
	if a.Client == nil {
		return nil, errors.New("B站客户端未初始化")
	}
	tracks, err := a.Client.SearchAudio(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Track, 0, len(tracks))
	for _, t := range tracks {
		out = append(out, Track{
			ID:       FormatID(a.Key(), t.BVID),
			Title:    t.Title,
			Artist:   t.Author,
			Note:     "B站",
			Source:   a.Key(),
			CoverURL: t.CoverURL,
			Seconds:  t.Duration,
			Playable: true,
		})
	}
	return out, nil
}

func (a BilibiliAdapter) Resolve(ctx context.Context, rawID string) (Stream, error) {
	if a.Client == nil {
		return Stream{}, errors.New("B站客户端未初始化")
	}
	st, err := a.Client.AudioURL(ctx, rawID)
	if err != nil {
		return Stream{}, err
	}
	return Stream{
		URL:      st.URL,
		Ext:      st.Ext,
		Quality:  st.Quality,
		Headers:  st.Headers,
		Duration: st.Duration,
		TTL:      10 * time.Minute,
	}, nil
}

// YouTubeAdapter adapts *youtube.Client to AudioSource.
type YouTubeAdapter struct {
	Client *youtube.Client
}

func (a YouTubeAdapter) Key() string   { return "youtube" }
func (a YouTubeAdapter) Label() string { return "YouTube" }

func (a YouTubeAdapter) Search(ctx context.Context, query string, limit int) ([]Track, error) {
	if a.Client == nil {
		return nil, errors.New("YouTube 客户端未初始化")
	}
	tracks, err := a.Client.SearchAudio(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Track, 0, len(tracks))
	for _, t := range tracks {
		out = append(out, Track{
			ID:       FormatID(a.Key(), t.VideoID),
			Title:    t.Title,
			Artist:   t.Author,
			Note:     "YouTube",
			Source:   a.Key(),
			CoverURL: t.CoverURL,
			Seconds:  t.Duration,
			Playable: true,
		})
	}
	return out, nil
}

func (a YouTubeAdapter) Resolve(ctx context.Context, rawID string) (Stream, error) {
	if a.Client == nil {
		return Stream{}, errors.New("YouTube 客户端未初始化")
	}
	st, err := a.Client.AudioURL(ctx, rawID)
	if err != nil {
		return Stream{}, err
	}
	return Stream{
		URL:      st.URL,
		Ext:      st.Ext,
		Quality:  st.Quality,
		Headers:  st.Headers,
		Duration: st.Duration,
		TTL:      30 * time.Minute,
	}, nil
}
