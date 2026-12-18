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

// NetEaseAdapter adapts *netease.Client to AudioSource and LyricProvider.
type NetEaseAdapter struct {
	Client  *netease.Client
	Session func() netease.Session
}

func (a NetEaseAdapter) Key() string   { return "netease" }
func (a NetEaseAdapter) Label() string { return "网易云" }

func (a NetEaseAdapter) session() netease.Session {
	if a.Session != nil {
		return a.Session()
	}
	return netease.Session{}
}

func (a NetEaseAdapter) Search(ctx context.Context, query string, limit int) ([]Track, error) {
	if a.Client == nil {
		return nil, errors.New("网易云客户端未初始化")
	}
	tracks, err := a.Client.SearchSongs(ctx, a.session(), query, limit)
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

func (a NetEaseAdapter) Resolve(ctx context.Context, rawID string) (Stream, error) {
	if a.Client == nil {
		return Stream{}, errors.New("网易云客户端未初始化")
	}
	st, err := a.Client.SongURL(ctx, a.session(), rawID, "exhigh")
	if err != nil {
		return Stream{}, err
	}
	return Stream{
		URL:      st.URL,
		Ext:      st.Type,
		Duration: st.Duration,
		TTL:      15 * time.Minute,
		Trial:    st.Trial,
	}, nil
}

func (a NetEaseAdapter) Lyrics(ctx context.Context, rawID string) ([]LyricLine, error) {
	if a.Client == nil {
		return nil, errors.New("网易云客户端未初始化")
	}
	lines, err := a.Client.SongTimedLyrics(ctx, a.session(), rawID)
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
		Headers:  st.Headers,
		Duration: st.Duration,
		TTL:      45 * time.Minute,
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
		Headers:  st.Headers,
		Duration: st.Duration,
		TTL:      30 * time.Minute,
	}, nil
}
