package main

import (
	"bytes"
	"context"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/shenjing023/interlude/internal/state"
)

func nativeTestApp(t *testing.T, w, h int) (*nsgotest.App, *nativeApp) {
	t.Helper()
	var model *nativeApp
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		model = newNativeApp(cx)
		inner := cx.Child()
		var node core.Node
		inner.Run(func() { fullKey.Provide(inner, model); node = fullUI(inner) })
		return node
	}, nsgotest.Size(core.Points(w), core.Points(h)),
		nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, Lifecycle: core.LifecycleActive, Audio: true, NowPlaying: true}),
		nsgotest.AssetReader(func(_ context.Context, file string, _ func(int64, int64)) ([]byte, error) {
			return os.ReadFile(filepath.Join("resources", filepath.FromSlash(file)))
		}),
		func(a *nsgotest.App) {
			a.AudioDurations = map[string]time.Duration{}
		})
	return app, model
}
func runState(app *nsgotest.App, m *nativeApp, run func()) {
	m.cx.Post(run)
	app.Settle()
}
func verifyNoWeb(t *testing.T, v *nsgotest.View) {
	t.Helper()
	if v.Kind == nsgotest.KindWeb {
		t.Fatal("app unexpectedly contains a WebView")
	}
	for _, child := range v.Children {
		verifyNoWeb(t, child)
	}
}
func nativeView(t *testing.T, a *nsgotest.App, id string) {
	t.Helper()
	v := a.Find("id:" + id)
	for v.Parent != nil {
		v = v.Parent
	}
	verifyNoWeb(t, v)
}
func seedNeteaseTrack(t *testing.T, app *nsgotest.App, m *nativeApp, id, title string) string {
	t.Helper()
	raw := []byte("ID3\x03\x00\x00\x00\x00\x00\x00")
	var err error
	runState(app, m, func() {
		path, e := m.cache.Put(id, "mp3", bytes.NewReader(raw), "")
		if e != nil {
			err = e
			return
		}
		d := 120 * time.Second
		app.AudioDurations[path] = d
		app.AudioDurations[(&url.URL{Scheme: "file", Path: path}).String()] = d
		m.remoteTrack[id] = nativeTrack{
			ID:       id,
			Title:    title,
			Artist:   "间奏乐队",
			Source:   "netease",
			Seconds:  120,
			Playable: true,
		}
		m.remoteLyrics[id] = []nativeLyric{
			{Time: 0, Text: "雾从地平线升起"},
			{Time: 30, Text: "晚风吹过旧窗台"},
			{Time: 75, Text: "轻点这里跳转歌词"},
		}
		m.refresh()
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}
func TestNativeFullMainFlow(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	id := seedNeteaseTrack(t, app, m, "r:netease:1001", "晚潮来信")
	nativeView(t, app, "page-home")
	app.Find("id:home-hero")
	app.Find("id:hero-play")
	if len(app.Query("id:row-likes")) != 0 || len(app.Query("id:row-recent")) != 0 || len(app.Query("id:row-create")) != 0 {
		t.Fatal("removed likes/recent/create home cards should not appear")
	}
	if len(app.Query("id:tab-local")) != 0 {
		t.Fatal("removed local tab should not appear")
	}
	app.Press("id:tab-search")
	if v := app.Find("id:search-input"); v.Kind != nsgotest.KindInput {
		t.Fatalf("search UI is not a native input: %v", v.Kind)
	}
	if len(app.Query("id:show-sources")) != 0 {
		t.Fatal("removed source filter drawer should not appear in search")
	}
	app.Find("id:filter-all")
	app.Find("id:filter-netease")
	app.Find("id:filter-bilibili")
	app.Find("id:filter-youtube")
	runState(app, m, func() {
		m.query = "晚潮来信"
		m.searchRows = []nativeTrack{m.remoteTrack[id]}
		m.navTo("result")
	})
	app.Find("id:page-result")
	app.Press("id:track-" + id)
	nativeView(t, app, "native-player")
	if m.current != id || !m.p.playing {
		t.Fatalf("bad playback: %s %v", m.current, m.p.playing)
	}
	app.Press("id:player-like")
	if len(app.Query("id:player-lyrics")) != 0 {
		t.Fatal("removed bottom/top lyrics button should not appear on player")
	}
	app.Press("id:player-cover")
	app.Find("id:player-lyrics-stage")
	if len(app.Query("id:player-lyrics-close")) != 0 {
		t.Fatal("removed top-right lyrics close button should not appear")
	}
	app.Find("id:lyric-0")
	app.Press("id:lyric-1")
	if m.p.position != 30*time.Second {
		t.Fatalf("lyric seek mismatch: got %v, want 30s", m.p.position)
	}
	app.Press("id:lyric-1")
	if len(app.Query("id:player-lyrics-stage")) != 0 {
		t.Fatal("tapping active lyric did not close lyrics stage")
	}
	app.Press("id:player-mode")
	app.Press("id:player-queue")
	app.Find("id:queue-sheet")
	if len(app.Query("id:queue-close")) != 0 || len(app.Query("id:queue-mode")) != 0 {
		t.Fatal("removed queue close and mode buttons should not appear")
	}
	app.Press("id:queue-backdrop")
	if len(app.Query("id:queue-sheet")) != 0 {
		t.Fatal("queue sheet did not close")
	}
	app.MediaCommand(core.MediaCommand{Kind: core.MediaPause})
	if m.p.playing || app.NowPlaying().Rate != 0 {
		t.Fatal("media pause lost process playback state")
	}
	runState(app, m, func() { m.tab("home") })
	app.Press("id:home-hero")
	app.Find("id:page-likes")
	app.Find("id:track-" + id)
}
func TestAllNativeRoutesAndThemes(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	for _, route := range nativeRoutes {
		runState(app, m, func() { m.tab("home"); m.navTo(route) })
		id := "page-" + route
		if route == "player" {
			id = "native-player"
		}
		nativeView(t, app, id)
	}
	runState(app, m, func() { m.tab("settings") })
	app.Find("id:row-login")
	app.Find("id:row-cache")
	if len(app.Query("id:row-connection")) != 0 || len(app.Query("id:row-plugins")) != 0 {
		t.Fatal("removed gateway settings should not appear")
	}
	if len(app.Query("id:theme-random")) != 0 {
		t.Fatal("removed random theme toggle should not appear in settings")
	}
	runState(app, m, func() { m.tab("home"); m.navTo("player") })
	v := app.Find("id:art-horizon")
	if v.Kind != nsgotest.KindCanvas || v.Frame.Size.Width < 385 {
		t.Fatalf("horizon mist not a native artwork: %+v", v)
	}
	if m.theme != "sun" {
		t.Fatalf("fixed single theme not locked: theme=%q", m.theme)
	}
}
func TestNativeAccountAndHeroPlay(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	id := seedNeteaseTrack(t, app, m, "r:netease:2001", "晚潮来信")
	runState(app, m, func() { m.navTo("login") })
	app.Find("id:auth-start")
	if len(app.Query("id:demo-qr")) != 0 {
		t.Fatal("removed demo QR should not appear on login page")
	}
	runState(app, m, func() { m.navTo("cloud") })
	app.Find("id:row-login")
	runState(app, m, func() { m.navTo("recommend") })
	app.Find("id:row-login")
	runState(app, m, func() { m.navTo("daily") })
	app.Find("id:row-login")
	runState(app, m, func() {
		m.favorite(id)
		m.commitFavorite()
		m.tab("home")
	})
	app.Press("id:home-hero")
	app.Find("id:page-likes")
	app.Find("id:track-" + id)
	runState(app, m, func() { m.tab("home") })
	app.Press("id:hero-play")
	nativeView(t, app, "native-player")
	if m.current != id || !m.p.playing {
		t.Fatalf("hero-play did not start liked track: current=%q playing=%v", m.current, m.p.playing)
	}
	data, e := state.Read(m.path)
	if e != nil || !bytes.Contains(data.Prefs, []byte(id)) {
		t.Fatalf("liked track not durable: %v", e)
	}
}
func TestNativeCacheClearConfirmDialog(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	seedNeteaseTrack(t, app, m, "r:netease:3001", "缓存测试")
	app.Press("id:tab-settings")
	app.Press("id:row-cache")
	app.Find("id:cache-confirm-dialog")
	app.Press("id:cache-cancel")
	if len(app.Query("id:cache-confirm-dialog")) != 0 {
		t.Fatal("cache confirm dialog did not dismiss on cancel")
	}
	if count, _ := m.cache.Stats(); count != 1 {
		t.Fatalf("cancel should keep cache intact, got count=%d", count)
	}
	app.Press("id:row-cache")
	app.Find("id:cache-confirm-dialog")
	app.Press("id:cache-confirm")
	if len(app.Query("id:cache-confirm-dialog")) != 0 {
		t.Fatal("cache confirm dialog did not dismiss on confirm")
	}
	if count, _ := m.cache.Stats(); count != 0 {
		t.Fatalf("confirm should clear cache, got count=%d", count)
	}
}

func TestSearchHistoryAndClear(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	runState(app, m, func() {
		m.recordSearchHistory("晚潮来信")
		m.recordSearchHistory("夜曲")
		m.recordSearchHistory("晚潮来信")
		m.tab("search")
	})
	if len(m.prefs.SearchHistory) != 2 || m.prefs.SearchHistory[0] != "晚潮来信" || m.prefs.SearchHistory[1] != "夜曲" {
		t.Fatalf("unexpected search history: %v", m.prefs.SearchHistory)
	}
	app.Find("id:history-0")
	app.Find("id:history-1")
	app.Press("id:clear-search-history")
	if len(m.prefs.SearchHistory) != 0 {
		t.Fatalf("expected empty search history after clear, got %v", m.prefs.SearchHistory)
	}
	if len(app.Query("id:history-0")) != 0 {
		t.Fatal("history chips should disappear after clear")
	}
}

func TestCachedBadgeAndCoverPropagation(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	id := seedNeteaseTrack(t, app, m, "r:netease:4001", "雾窗")
	runState(app, m, func() {
		tr := m.remoteTrack[id]
		tr.Cover = "https://example.invalid/cover.jpg"
		m.remoteTrack[id] = tr
		m.refresh()
	})
	tr, ok := m.track(id)
	if !ok {
		t.Fatal("seeded track not found")
	}
	if !tr.Cached {
		t.Fatal("expected seeded cached track to report Cached=true")
	}
	if tr.Cover != "https://example.invalid/cover.jpg" {
		t.Fatalf("cover not preserved: %q", tr.Cover)
	}
	runState(app, m, func() {
		_ = m.cache.Clear()
		m.refresh()
	})
	tr, _ = m.track(id)
	if tr.Cached {
		t.Fatal("expected Cached=false after cache clear")
	}
}
