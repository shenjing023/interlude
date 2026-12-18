package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"

	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/demoflow"
	"github.com/shenjing023/interlude/internal/localmedia"
	"github.com/shenjing023/interlude/internal/sources"
	"github.com/shenjing023/interlude/internal/state"
)

var (
	fullUI  = compiler.App(sunSource, "nativeui/FullApp.tsx")
	fullKey = core.NewKey[*nativeApp]("interlude.nativeApp", nil)
)

type hiddenScrollbar struct{}

func (hiddenScrollbar) Scrollbar(_ *core.Scope, _ *core.Ref, _ bool) core.Node {
	return core.View{}
}

// One navigation stack and one player are used by all themes, offline and connected.
var nativeRoutes = []string{
	"home", "list", "likes", "recent", "search", "result", "empty", "player", "lyrics", "queue",
	"source", "fallback", "blocked", "song", "add", "create", "settings", "plugins", "login",
	"local", "import", "cloud", "recommend", "daily", "connection",
}

type nativeTrack struct {
	ID, Title, Artist, Note, Source string
	Seconds, Art                    int
	Liked, Playable                 bool
}
type nativeRow struct {
	ID, Label, Note, Action string
	On                      bool
}
type nativeCollection struct {
	ID, Name, Note string
	Songs          []string
}
type nativeScreen struct {
	ListID, ActiveTab, Feedback, Current, NextTitle                                            string
	CanUndo                                                                                    bool
	Prompt, QueueSize                                                                          int
	Disabled                                                                                   []string
	Route, Theme, Problem, Query, Filter, Notice, Selected, Playlist, Auth, Handle, QR, Server string
	CanBack, Demo, Configured, Busy, Random, Confirmed, HasMore, LeftHand                      bool
	Rows                                                                                       []nativeRow
	Tracks                                                                                     []nativeTrack
}
type nativePlayback struct {
	Track              nativeTrack
	Position, Duration float64
	Playing            bool
	Lyrics             []string
	Problem            string
}
type nativePrefs struct {
	Fixed                     catalog.Style
	Demo, DemoSigned, LeftHand bool
	Disabled, Likes, Recent []string
	Mixes                   []nativeCollection
	Saved                   []nativeTrack
}
type nativeApp struct {
	cx                                                        *core.Scope
	p                                                         *controller
	screen                                                    *core.Signal[*nativeScreen]
	player                                                    *core.Signal[*nativePlayback]
	path, route, theme                                        string
	nav                                                       []nativeLocation
	message                                                   *feedback
	pending                                                   *pendingFavorite
	hidden                                                    string
	prompt                                                    int
	prefs                                                     nativePrefs
	local                                                     *localmedia.Library
	selected, playlist, current, currentSource, query, filter string
	problem, notice, handle                                   string
	queue                                                     []string
	playErr                                                   string
	onlyVideo, importing                                      bool
	searchEpoch, accountEpoch                                 uint64
	searchRows                                                []nativeTrack
	searchNext                                                string
	searchBusy                                                bool
	remoteTrack                                               map[string]nativeTrack
	remoteMix                                                 map[string]nativeCollection
	remotePages                                               map[string][]string
	device                                                    sources.Device
	connPath                                                  string
	secretStore                                               core.Secrets
	ctx                                                       context.Context
	cancel                                                    context.CancelFunc
	authStatus, authURL, qr                                   string
	authExpires                                               time.Time
	retryAt                                                   time.Time
	authBusy                                                  bool
	lastSources                                               map[string]string
	demoAuth                                                  string
	demoExpires                                               time.Time
}

func fullRoot(cx *core.Scope) core.Node {
	a := newNativeApp(cx)
	inner := cx.Child()
	var node core.Node
	inner.Run(func() {
		fullKey.Provide(inner, a)
		node = fullUI(inner)
	})
	return node
}
func newNativeApp(cx *core.Scope) *nativeApp {
	a := &nativeApp{cx: cx, route: "home", filter: "all", lastSources: map[string]string{}, prefs: nativePrefs{Demo: true}, remoteTrack: map[string]nativeTrack{}, remoteMix: map[string]nativeCollection{}, remotePages: map[string][]string{}}
	a.ctx, a.cancel = context.WithCancel(context.Background())
	a.screen = core.NewSignal(cx, &nativeScreen{})
	a.player = core.NewSignal(cx, &nativePlayback{})
	var saved state.Local
	dir := cx.DataDir()
	if dir != "" {
		a.path = filepath.Join(dir, "native-interlude.json")
		saved, _ = state.Read(a.path)
		if len(saved.Prefs) > 0 {
			_ = json.Unmarshal(saved.Prefs, &a.prefs)
		}
		a.local, _ = localmedia.Open(filepath.Join(dir, "local-library"))
		a.connPath = filepath.Join(dir, "sources-private.json")
	} else {
		a.local, _ = localmedia.Open("")
	}
	theme, _ := catalog.ThemeFor(catalog.Sun)
	a.prefs.Fixed = catalog.Sun
	a.theme = string(theme.Key)
	a.save()
	a.p = &controller{cx: cx, theme: theme, index: theme.Order[0], order: slices.Clone(theme.Order), onState: a.updatePlayer, nativeAdvance: a.advance}
	a.loadSamples(theme)
	cx.SetAppearance(core.AppearanceDark)
	cx.SetStatusBar(core.StatusBarSetting{Foreground: core.StatusBarLight})
	// Suppress native platform scrollbars globally across every Scroll/List view
	// by providing a non-nil empty custom scrollbar node (see NSGo scrolling architecture).
	cx.SetScrollbars(hiddenScrollbar{})
	cx.Cleanup(func() { a.closeEdits(); a.cancel(); a.p.closePlayer() })
	cx.OnMediaCommand(a.p.media)
	cx.OnBackPress(a.back)
	a.shortcuts()
	audio.OnRouteChange(cx, func(r audio.RouteChange) {
		if r == audio.DeviceUnavailable && a.p.playing {
			a.p.media(core.MediaCommand{Kind: core.MediaPause})
		}
	})
	a.loadDevice()
	a.refresh()
	return a
}
func (a *nativeApp) save() bool {
	if a.path == "" {
		return true
	}
	b, err := json.Marshal(a.prefs)
	if err == nil && !state.ValidPrefs(b) {
		a.notice = "本地存储空间已满，未保存更改"
		return false
	}
	if err == nil {
		err = state.Write(a.path, state.Local{LastTheme: catalog.Style(a.theme), Prefs: b})
	}
	if err != nil {
		a.notice = "无法写入本地存储，请检查可用空间"
		return false
	}
	return true
}
func (a *nativeApp) loadSamples(t catalog.Theme) {
	a.queue = nil
	for _, i := range t.Order {
		a.queue = append(a.queue, fmt.Sprintf("s:%s:%d", t.Key, i))
	}
	if len(a.queue) > 0 {
		a.assign(a.queue[0], "local", false, false)
	}
}
func (a *nativeApp) navTo(route string) {
	if !slices.Contains(nativeRoutes, route) || route == a.route {
		return
	}
	a.push(route)
	if route != "search" {
		a.prompt = 0
	}
	if a.route == "import" {
		a.onlyVideo = false
	}
	if slices.Contains([]string{"result", "empty"}, a.route) && route != "search" && route != "source" && route != "song" {
		a.searchEpoch++
		a.searchBusy = false
	}
	a.route = route
	a.problem = ""
	a.notice = ""
	a.refresh()
}
func (a *nativeApp) back() bool {
	if len(a.nav) == 0 {
		return false
	}
	if a.route == "search" || a.route == "result" || a.route == "empty" {
		a.searchEpoch++
		a.searchBusy = false
	}
	if a.route == "import" {
		a.onlyVideo = false
	}
	a.prompt = 0
	loc := a.nav[len(a.nav)-1]
	a.route, a.selected, a.playlist = loc.route, loc.selected, loc.playlist
	a.nav = a.nav[:len(a.nav)-1]
	a.problem = ""
	a.notice = ""
	a.refresh()
	return true
}
func (a *nativeApp) tab(route string) {
	if !slices.Contains([]string{"home", "search", "local", "settings"}, route) {
		return
	}
	a.searchEpoch++
	a.searchBusy = false
	a.nav = nil
	a.prompt = 0
	a.onlyVideo = false
	if route != "home" {
		a.nav = []nativeLocation{{route: "home"}}
	}
	a.route = route
	a.problem = ""
	a.notice = ""
	a.refresh()
}
func (a *nativeApp) fail(s string)         { a.problem = s; a.refresh() }
func (a *nativeApp) allowed(p string) bool { return !slices.Contains(a.prefs.Disabled, p) }
func platformName(p string) string {
	for _, x := range sources.Providers() {
		if p == x.ID {
			return x.Label
		}
	}
	if p == "qq" {
		return "QQ 音乐"
	}
	return "本地"
}
func (a *nativeApp) localTrack(s localmedia.Song) nativeTrack {
	return nativeTrack{ID: "l:" + s.ID, Title: s.Title, Artist: "本地媒体", Note: "已导入", Source: "local", Seconds: int(s.LengthMS / 1000), Art: 2, Liked: s.Liked, Playable: true}
}
func (a *nativeApp) track(id string) (nativeTrack, bool) {
	if id == "" || id == a.hidden {
		return nativeTrack{}, false
	}
	t, ok := a.rawTrack(id)
	return a.displayTrack(t), ok
}
func (a *nativeApp) rawTrack(id string) (nativeTrack, bool) {
	if t, ok := a.remoteTrack[id]; ok {
		t.Liked = slices.Contains(a.prefs.Likes, id)
		return t, true
	}
	for _, t := range a.prefs.Saved {
		if t.ID == id {
			t.Liked = slices.Contains(a.prefs.Likes, id)
			return t, true
		}
	}
	if q, ok := strings.CutPrefix(id, "d:"); ok {
		s, yes := demoflow.Lookup(q)
		if !yes {
			return nativeTrack{}, false
		}
		return nativeTrack{ID: id, Title: s.Title, Artist: s.Artist, Note: "演示 · 原创试听", Source: "demo", Seconds: s.Seconds, Art: 1, Liked: slices.Contains(a.prefs.Likes, id), Playable: true}, true
	}
	if q, ok := strings.CutPrefix(id, "l:"); ok {
		s, yes := a.local.Get(q)
		if !yes {
			return nativeTrack{}, false
		}
		return a.localTrack(s), true
	}
	if tail, ok := strings.CutPrefix(id, "s:"); ok {
		key, iText, paired := strings.Cut(tail, ":")
		i, err := strconv.Atoi(iText)
		theme, found := catalog.ThemeFor(catalog.Style(key))
		if !paired || err != nil || !found {
			return nativeTrack{}, false
		}
		s, yes := theme.Track(i)
		if !yes {
			return nativeTrack{}, false
		}
		return nativeTrack{ID: id, Title: s.Title, Artist: s.Artist, Note: "内置 · 原创试听", Source: "local", Seconds: s.Seconds, Art: i % 3, Liked: slices.Contains(a.prefs.Likes, id), Playable: true}, true
	}
	return nativeTrack{}, false
}
func (a *nativeApp) tracks(ids []string) []nativeTrack {
	r := make([]nativeTrack, 0, len(ids))
	for _, id := range ids {
		if t, ok := a.track(id); ok {
			r = append(r, t)
		}
	}
	return r
}
func (a *nativeApp) asset(id, provider string) (uri string, ok bool) {
	if id == a.hidden {
		return "", false
	}
	switch {
	case strings.HasPrefix(id, "d:"):
		data, found := demoflow.Resolve(demoflow.Pick{ID: id[2:], Source: provider})
		return "asset:" + data.Asset, found && a.allowed(provider)
	case strings.HasPrefix(id, "l:"):
		s, found := a.local.Get(id[2:])
		if !found {
			return "", false
		}
		return a.local.Path(s), true
	case strings.HasPrefix(id, "s:"):
		key, idx, found := strings.Cut(id[2:], ":")
		k, err := strconv.Atoi(idx)
		theme, yes := catalog.ThemeFor(catalog.Style(key))
		if !found || err != nil || !yes {
			return "", false
		}
		t, ok := theme.Track(k)
		return "asset:" + t.Asset, ok
	}
	return "", false
}
func (a *nativeApp) assign(id, source string, play, record bool) bool {
	t, ok := a.track(id)
	if !ok {
		return false
	}
	uri, ok := a.asset(id, source)
	if !ok {
		return false
	}
	if id != a.current {
		a.p.closePlayer()
		a.p.position = 0
		a.p.nativeItem = &playbackItem{uri: uri, title: t.Title, artist: t.Artist, album: "间奏", duration: time.Duration(t.Seconds) * time.Second}
	} else if source != a.currentSource {
		play = a.p.playing
	}
	a.playErr = ""
	a.current, a.currentSource = id, source
	if strings.HasPrefix(id, "d:") {
		a.lastSources[id] = source
	}
	if !slices.Contains(a.queue, id) {
		a.queue = append(a.queue, id)
	}
	a.p.set(play)
	a.p.publish()
	if record && play {
		a.record(id)
	}
	a.updatePlayer("")
	return true
}
func (a *nativeApp) record(id string) {
	before := a.prefs.Recent
	last := slices.DeleteFunc(slices.Clone(a.prefs.Recent), func(t string) bool { return t == id })
	a.prefs.Recent = append([]string{id}, last...)
	if len(a.prefs.Recent) > 60 {
		a.prefs.Recent = a.prefs.Recent[:60]
	}
	if !a.save() {
		a.prefs.Recent = before
	}
}
func (a *nativeApp) updatePlayer(problem string) {
	if problem != "" {
		a.playErr = "无法播放这首音频"
	}
	t, _ := a.track(a.current)
	if strings.HasPrefix(a.current, "d:") {
		t.Note = platformName(a.currentSource) + " · 演示试听"
	}
	var lyrics []string
	if s, ok := demoflow.Lookup(strings.TrimPrefix(a.current, "d:")); ok && strings.HasPrefix(a.current, "d:") {
		lyrics = s.Lyrics
	}
	a.player.Set(&nativePlayback{Track: t, Position: a.p.position.Seconds(), Duration: a.p.activeDuration().Seconds(), Playing: a.p.playing, Lyrics: lyrics, Problem: a.playErr})
}
func (a *nativeApp) sourceFor(id string) string {
	if id == a.hidden || strings.HasPrefix(id, "r:") {
		return ""
	}
	if !strings.HasPrefix(id, "d:") {
		return "local"
	}
	s, ok := demoflow.Lookup(id[2:])
	if !ok {
		return ""
	}
	if p := a.lastSources[id]; p != "" && a.allowed(p) && s.From[p] == demoflow.Play {
		return p
	}
	for _, p := range []string{"netease", "bilibili", "youtube"} {
		if a.allowed(p) && s.From[p] == demoflow.Play {
			return p
		}
	}
	return ""
}
func (a *nativeApp) advance(dir int, play, ended bool) {
	if len(a.queue) == 0 {
		a.p.set(false)
		a.updatePlayer("")
		return
	}
	at := slices.Index(a.queue, a.current)
	for n := 0; n < len(a.queue); n++ {
		at = nextIndex(at, dir, len(a.queue))
		id := a.queue[at]
		if id == a.current {
			a.p.rewindSelected(play, ended)
			a.updatePlayer("")
			return
		}
		if source := a.sourceFor(id); source != "" && a.assign(id, source, play, true) {
			a.refresh()
			return
		}
	}
	a.p.set(false)
	a.updatePlayer("")
}
func (a *nativeApp) play(id string) {
	if _, ok := a.track(id); !ok {
		return
	}
	a.selected = id
	if strings.HasPrefix(id, "d:") {
		t, _ := demoflow.Lookup(id[2:])
		p := a.filter
		if a.route != "result" || p == "all" || p == "" {
			p = "netease"
			if last := a.lastSources[id]; last != "" && a.allowed(last) {
				p = last
			}
		}
		if t.From[p] == demoflow.Play && a.allowed(p) {
			a.pick(p)
			return
		}
		a.openSources()
		return
	}
	if a.assign(id, "local", true, true) {
		a.navTo("player")
		a.updatePlayer("")
		a.refresh()
		return
	}
	a.openSources()
}
func (a *nativeApp) openSources() {
	if len(a.sourceRows()) == 0 {
		if a.route == "blocked" {
			a.fail("仍然没有可用来源，请试试其他版本")
			return
		}
		a.navTo("blocked")
	} else {
		a.navTo("source")
	}
}
func (a *nativeApp) pick(id string) {
	track := a.selected
	if !a.assign(track, id, true, true) {
		a.fail("没有可播放的授权音频")
		return
	}
	if strings.HasPrefix(track, "d:") && id != "netease" && a.route == "source" {
		a.navTo("fallback")
	} else {
		a.navTo("player")
	}
	a.updatePlayer("")
	a.refresh()
}
func (a *nativeApp) seek(f float64) {
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
		return
	}
	a.p.media(core.MediaCommand{Kind: core.MediaSeek, Position: time.Duration(f * float64(a.p.activeDuration()))})
}
func (a *nativeApp) importFile(video bool) {
	if a.importing {
		return
	}
	if a.local.ReadOnly() {
		a.fail(localmedia.ErrLibraryReadOnly.Error())
		return
	}
	if video && !a.onlyVideo {
		a.fail("请先确认有权处理这份视频")
		return
	}
	if !a.commitFavorite() {
		return
	}
	if a.hidden != "" {
		a.settleMessage()
	}
	a.importing = true
	a.problem = ""
	a.refresh()
	types := []string{".mp3", ".m4a", ".wav", ".flac"}
	if video {
		types = []string{".mp4", ".mov"}
	}
	a.cx.PickFiles(core.PickFilesOptions{Types: types}, func(f []core.File, err error) {
		if err != nil || len(f) == 0 {
			a.importing = false
			if err != nil {
				a.problem = "文件选择器暂不可用"
			}
			a.refresh()
			return
		}
		file := f[0]
		copy := a.local.Clone()
		go func() {
			if file.Temporary {
				defer os.Remove(file.Path)
			}
			_, e := copy.Import(file.Path, file.Name, video)
			a.cx.Post(func() {
				a.importing = false
				if e != nil {
					a.problem = localmedia.PublicError(e).Error()
				} else {
					a.local = copy
					a.onlyVideo = false
					if a.route == "import" {
						a.tab("local")
					}
					a.notice = "已导入本地音频"
				}
				a.refresh()
			})
		}()
	})
}
func (a *nativeApp) openWebsite(raw string) {
	// Optional official search/authorization only. A website is never supplied to the native audio player.
	parsed, e := url.Parse(raw)
	if e != nil || raw == "" || parsed.Scheme != "https" {
		a.fail("官方链接不可用")
		return
	}
	a.cx.OpenURL(raw, func(ok bool) {
		if !ok {
			a.fail("设备无法打开官方链接")
		}
	})
}

func init() {
	tsx.RegisterFunctions("interlude/full", map[string]any{
		"readScreen":   func(cx *core.Scope) nativeScreen { return *fullKey.Use(cx).screen.Get() },
		"readPlayback": func(cx *core.Scope) nativePlayback { return *fullKey.Use(cx).player.Get() },
		"nav":          func(cx *core.Scope, route string) { fullKey.Use(cx).navTo(route) },
		"tab":          func(cx *core.Scope, route string) { fullKey.Use(cx).tab(route) },
		"back":         func(cx *core.Scope) { fullKey.Use(cx).back() },
		"action":       func(cx *core.Scope, kind, id string) { fullKey.Use(cx).action(kind, id) },
		"submit":       func(cx *core.Scope, kind, text, extra string) { fullKey.Use(cx).submit(kind, text, extra) },
		"seek":         func(cx *core.Scope, fraction float64) { fullKey.Use(cx).seek(fraction) },
		"toggle":       func(cx *core.Scope) { fullKey.Use(cx).toggle() },
		"previous":       func(cx *core.Scope) { fullKey.Use(cx).p.media(core.MediaCommand{Kind: core.MediaPrevious}) },
		"next":           func(cx *core.Scope) { fullKey.Use(cx).p.media(core.MediaCommand{Kind: core.MediaNext}) },
		"keyboardHeight": func(cx *core.Scope) float64 { return float64(cx.Env().KeyboardHeight()) },
	})
}
