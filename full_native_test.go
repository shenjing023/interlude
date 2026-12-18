package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/sources"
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
			for _, t := range catalog.All() {
				for _, s := range t.Tracks {
					a.AudioDurations["asset:"+s.Asset] = s.Duration()
				}
			}
		})
	return app, model
}
func runState(app *nsgotest.App, m *nativeApp, run func()) {
	m.cx.Post(run)
	app.Settle()
}
func nativeView(t *testing.T, a *nsgotest.App, id string) {
	t.Helper()
	v := a.Find("id:" + id)
	for v.Parent != nil {
		v = v.Parent
	}
	verifyNoWeb(t, v)
}
func TestNativeFullMainFlow(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	nativeView(t, app, "page-home")
	app.Press("id:tab-search")
	if v := app.Find("id:search-input"); v.Kind != nsgotest.KindInput {
		t.Fatalf("search UI is not a native input: %v", v.Kind)
	}
	app.Commit("id:search-input", "晚潮来信")
	app.Press("id:submit-search")
	app.Find("id:page-result")
	app.Press("id:track-d:letter")
	app.Find("id:page-source")
	app.Press("id:row-bilibili")
	app.Find("id:page-fallback")
	if m.current != "d:letter" || m.currentSource != "bilibili" || !m.p.playing {
		t.Fatalf("bad fallback: %s %s %v", m.current, m.currentSource, m.p.playing)
	}
	app.Press("id:row-player")
	nativeView(t, app, "native-player")
	app.Press("id:player-like")
	if len(app.Query("id:player-lyrics")) != 0 {
		t.Fatal("removed bottom/top lyrics button should not appear on player")
	}
	app.Press("id:player-cover")
	app.Find("id:lyric-0")
	app.Press("id:lyric-1")
	if m.p.position != 63*time.Second {
		t.Fatalf("lyric seek: %v", m.p.position)
	}
	app.Press("id:player-lyrics-close")
	app.Press("id:player-queue")
	app.Find("id:page-queue")
	app.Back()
	app.MediaCommand(core.MediaCommand{Kind: core.MediaPause})
	if m.p.playing || app.NowPlaying().Rate != 0 {
		t.Fatal("media pause lost process playback state")
	}
	runState(app, m, func() { m.tab("home"); m.navTo("likes") })
	app.Find("id:track-d:letter")
	runState(app, m, func() { m.tab("home"); m.navTo("recent") })
	app.Find("id:track-d:letter")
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
	if len(app.Query("id:theme-random")) != 0 {
		t.Fatal("removed random theme toggle should not appear in settings")
	}
	runState(app, m, func() { m.tab("home"); m.navTo("player") })
	v := app.Find("id:art-horizon")
	if v.Kind != nsgotest.KindCanvas || v.Frame.Size.Width < 385 {
		t.Fatalf("horizon mist not a native artwork: %+v", v)
	}
	if m.theme != string(catalog.Sun) || m.prefs.Fixed != catalog.Sun {
		t.Fatalf("fixed single theme not locked: theme=%q fixed=%q", m.theme, m.prefs.Fixed)
	}
	saved, err := state.Read(m.path)
	if err != nil || saved.LastTheme != catalog.Style(m.theme) {
		t.Fatalf("launch preferences: %+v %v", saved, err)
	}
}
func TestNativeDemoAccountAndPlaylists(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	runState(app, m, func() { m.navTo("login") })
	app.Press("id:auth-start")
	app.Find("id:demo-qr")
	app.Press("id:auth-scan")
	app.Press("id:auth-approve")
	app.Press("id:auth-playlists")
	app.Find("id:page-cloud")
	app.Find("text:海岸录音册")
	runState(app, m, func() { m.navTo("recommend") })
	app.Find("text:傍晚雷达")
	runState(app, m, func() { m.navTo("daily") })
	app.Find("text:小岛失眠")
	runState(app, m, func() { m.selected = "d:letter"; m.navTo("add") })
	app.Press("id:add-create")
	app.Commit("id:playlist-name", "夜航")
	app.Press("id:create-playlist")
	app.Find("id:page-list")
	app.Find("id:track-d:letter")
	f := m.prefs.Mixes[0]
	if f.Name != "夜航" || !slices.Equal(f.Songs, []string{"d:letter"}) {
		t.Fatalf("wrong saved playlist %+v", f)
	}
	data, e := state.Read(m.path)
	if e != nil || !bytes.Contains(data.Prefs, []byte("夜航")) {
		t.Fatalf("playlist not durable: %v", e)
	}
}
func TestNativeLocalImportAndExtract(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	audioFile, _ := filepath.Abs("resources/audio/sun-00.mp3")
	videoFile, _ := filepath.Abs("internal/localmedia/testdata/sine-and-bars.mp4")
	original, err := os.ReadFile(videoFile)
	if err != nil {
		t.Fatal(err)
	}
	app.PickFiles = func(req nsgotest.FilePick) []core.File {
		if slices.Contains(req.Types, ".mp4") {
			return []core.File{{Name: "彩条.mp4", Path: videoFile}}
		}
		return []core.File{{Name: "导入测试.mp3", Path: audioFile}}
	}
	runState(app, m, func() { m.tab("local"); m.navTo("import") })
	app.Press("id:import-audio")
	app.WaitFor("text:导入测试", 6*time.Second)
	if len(m.local.Songs) != 1 {
		t.Fatalf("app import didn't load %+v", m.local.Songs)
	}
	runState(app, m, func() { m.navTo("import") })
	if len(app.Query("id:import-video")) != 0 {
		t.Fatal("saw extraction before rights confirmation")
	}
	app.Press("id:video-options")
	app.Press("id:import-consent")
	app.Press("id:import-video")
	app.WaitFor("text:彩条", 6*time.Second)
	if len(m.local.Songs) != 2 || !strings.HasSuffix(m.local.Songs[1].File, ".m4a") {
		t.Fatalf("extraction output: %+v", m.local.Songs)
	}
	after, e := os.ReadFile(videoFile)
	if e != nil || !bytes.Equal(original, after) {
		t.Fatalf("original upload changed: %v", e)
	}
	song := m.local.Songs[1]
	path := m.local.Path(song)
	d := time.Duration(song.LengthMS) * time.Millisecond
	app.AudioDurations[path] = d
	app.AudioDurations[(&url.URL{Scheme: "file", Path: path}).String()] = d
	app.Press("id:track-l:" + song.ID)
	app.Find("id:native-player")
	if m.current != "l:"+m.local.Songs[1].ID || !m.p.playing {
		t.Fatal("not playing imported AAC")
	}
	runState(app, m, func() {
		m.queue = []string{m.current}
		m.action("now-song", "")
		m.action("remove-local", m.current)
	})
	if len(m.local.Songs) != 2 || m.hidden != "l:"+song.ID || m.p.playing || len(app.Query("id:track-l:"+song.ID)) != 0 {
		t.Fatal("removed song must be hidden but not destroyed before undo expires")
	}
	app.Press("id:undo")
	app.Find("id:track-l:" + song.ID)
	if m.current != "l:"+song.ID || m.p.playing || !slices.Equal(m.queue, []string{m.current}) {
		t.Fatal("undo should restore the original paused selection")
	}
	runState(app, m, func() {
		m.queue = []string{m.current}
		m.action("remove-local", m.current)
		m.settleMessage()
		m.refresh()
	})
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("private copy was not deleted after the undo window")
	}
	if data, err := os.ReadFile(videoFile); err != nil || !bytes.Equal(data, original) {
		t.Fatal("remove changed the original file")
	}
	if len(m.local.Songs) != 1 || m.p.playing || !strings.HasPrefix(m.current, "s:") {
		t.Fatal("removing current last queue item did not select a paused offline fallback")
	}
}

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestNativeSearchRejectsStalePlatformReply(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	prev := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = prev })
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	http.DefaultTransport = testTransport(func(r *http.Request) (*http.Response, error) {
		var req sources.Call
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return nil, err
		}
		out := sources.Reply{OK: true}
		if req.Action == sources.SearchYouTubeAction {
			close(entered)
			<-release
			defer close(done)
			out.Videos = []sources.Video{{Provider: "youtube", ID: "M7lc1UVf-VE", Title: "慢返回的 YouTube 结果"}}
		} else {
			out.Tracks = []sources.Track{{ID: "42", Title: "新的网易云结果"}}
		}
		b, _ := json.Marshal(out)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b)), Header: make(http.Header)}, nil
	})
	runState(app, m, func() {
		m.prefs.Demo = false
		m.device = sources.Device{URL: "https://interlude.test", Code: strings.Repeat("x", 24)}
		m.tab("search")
		m.search("slow", "youtube", false)
	})
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("first request not in flight")
	}
	runState(app, m, func() { m.search("fresh", "netease", false) })
	app.WaitFor("text:新的网易云结果", 5*time.Second)
	close(release)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("slow transport not returned")
	}
	time.Sleep(50 * time.Millisecond)
	app.Settle()
	if len(m.searchRows) != 1 || m.searchRows[0].Source != "netease" || m.query != "fresh" {
		t.Fatalf("cross-provider overwrite: %+v", m.searchRows)
	}
}
