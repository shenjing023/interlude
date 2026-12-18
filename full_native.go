package main

import (
	"context"
	"encoding/json"
	"math"
	"math/rand/v2"
	"path/filepath"

	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/shenjing023/interlude/internal/audiocache"
	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/netease"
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
	"home", "list", "likes", "recent", "search", "result", "empty", "player",
	"settings", "cloud", "recommend", "daily",
}

type nativeTrack struct {
	ID, Title, Artist, Note, Source string
	Seconds, Art                    int
	Liked, Playable, VIP            bool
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
	ListID, ActiveTab, Feedback, Current, NextTitle, PlayMode, CacheSize               string
	Sheet                                                                              string
	CanUndo, QueueOpen                                                                 bool
	Prompt, QueueSize, CacheCount                                                      int
	Route, Theme, Problem, Query, Filter, Notice, Selected, Playlist, Auth, Handle, QR string
	CanBack, Busy, Random, LeftHand                                                    bool
	SheetTrack                                                                         nativeTrack
	SheetRows                                                                          []nativeRow
	Rows                                                                               []nativeRow
	Tracks                                                                             []nativeTrack
	QueueTracks                                                                        []nativeTrack
}
type nativeLyric struct {
	Time float64
	Text string
}
type nativePlayback struct {
	Track              nativeTrack
	Position, Duration float64
	Playing            bool
	PlayMode           string
	Lyrics             []nativeLyric
	Problem            string
}
type nativePrefs struct {
	Fixed         catalog.Style
	PlayMode      string
	LeftHand      bool
	Likes, Recent []string
	Mixes         []nativeCollection
	Saved         []nativeTrack
}
type nativeApp struct {
	cx                                   *core.Scope
	p                                    *controller
	screen                               *core.Signal[*nativeScreen]
	player                               *core.Signal[*nativePlayback]
	path, route, theme                   string
	nav                                  []nativeLocation
	message                              *feedback
	pending                              *pendingFavorite
	prompt                               int
	prefs                                nativePrefs
	cache                                *audiocache.Cache
	selected, playlist, current, query   string
	filter                               string
	problem, notice, handle              string
	queue                                []string
	sheet, sheetFrom                     string
	playErr                              string
	searchEpoch, accountEpoch, playEpoch uint64
	searchRows                           []nativeTrack
	searchBusy                           bool
	remoteTrack                          map[string]nativeTrack
	remoteMix                            map[string]nativeCollection
	remotePages                          map[string][]string
	remoteURL                            map[string]cachedNeteaseStream
	remoteLyrics                         map[string][]nativeLyric
	ncm                                  *netease.Client
	ncmSession                           netease.Session
	ncmPath                              string
	secretStore                          core.Secrets
	ctx                                  context.Context
	cancel                               context.CancelFunc
	authStatus, authKey, authURL, qr     string
	authExpires                          time.Time
	authBusy, pollBusy                   bool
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
	a := &nativeApp{cx: cx, route: "home", filter: "netease", remoteTrack: map[string]nativeTrack{}, remoteMix: map[string]nativeCollection{}, remotePages: map[string][]string{}, remoteURL: map[string]cachedNeteaseStream{}, remoteLyrics: map[string][]nativeLyric{}, ncm: netease.NewClient()}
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
		a.cache, _ = audiocache.Open(filepath.Join(dir, "audio-cache"), audiocache.DefaultMaxBytes)
		a.ncmPath = filepath.Join(dir, "netease-session.json")
	}
	theme, _ := catalog.ThemeFor(catalog.Sun)
	a.prefs.Fixed = catalog.Sun
	a.theme = string(theme.Key)
	a.save()
	a.p = &controller{cx: cx, theme: theme, index: theme.Order[0], order: slices.Clone(theme.Order), onState: a.updatePlayer, nativeAdvance: a.advance}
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
	a.loadNeteaseSession()
	a.resumeAuth()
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

func (a *nativeApp) openSheet(name string) {
	if !slices.Contains([]string{"queue", "song", "add", "create", "login"}, name) {
		return
	}
	if name == "create" {
		a.sheetFrom = a.sheet
	} else {
		a.sheetFrom = ""
	}
	a.sheet = name
	a.problem = ""
	a.notice = ""
	a.refresh()
}
func (a *nativeApp) closeSheet() {
	if a.sheet == "" {
		return
	}
	if a.sheet == "create" && a.sheetFrom == "add" {
		a.sheet = "add"
		a.sheetFrom = ""
	} else {
		a.sheet = ""
		a.sheetFrom = ""
	}
	a.problem = ""
	a.notice = ""
	a.refresh()
}
func (a *nativeApp) navTo(route string) {
	if slices.Contains([]string{"song", "add", "create", "login"}, route) {
		a.openSheet(route)
		return
	}
	if !slices.Contains(nativeRoutes, route) || route == a.route {
		return
	}
	a.sheet = ""
	a.sheetFrom = ""
	a.push(route)
	if route != "search" {
		a.prompt = 0
	}
	if slices.Contains([]string{"result", "empty"}, a.route) && route != "search" {
		a.searchEpoch++
		a.searchBusy = false
	}
	a.route = route
	a.problem = ""
	a.notice = ""
	a.refresh()
}
func (a *nativeApp) back() bool {
	if a.sheet != "" {
		a.closeSheet()
		return true
	}
	if len(a.nav) == 0 {
		return false
	}
	if a.route == "search" || a.route == "result" || a.route == "empty" {
		a.searchEpoch++
		a.searchBusy = false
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
	if !slices.Contains([]string{"home", "search", "settings"}, route) {
		return
	}
	a.sheet = ""
	a.sheetFrom = ""
	a.searchEpoch++
	a.searchBusy = false
	a.nav = nil
	a.prompt = 0
	if route != "home" {
		a.nav = []nativeLocation{{route: "home"}}
	}
	a.route = route
	a.problem = ""
	a.notice = ""
	a.refresh()
}
func (a *nativeApp) fail(s string) { a.problem = s; a.refresh() }
func (a *nativeApp) track(id string) (nativeTrack, bool) {
	if id == "" {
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
	if !strings.HasPrefix(id, "r:netease:") || provider != "netease" {
		return "", false
	}
	if a.cache != nil {
		if p, ok := a.cache.Path(id); ok {
			return p, true
		}
	}
	st, ok := a.remoteURL[id]
	if !ok || st.url == "" || !time.Now().Before(st.expires) {
		return "", false
	}
	return st.url, true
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
	}
	a.playErr = ""
	a.current = id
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
	var lyrics []nativeLyric
	if strings.HasPrefix(a.current, "r:netease:") {
		lyrics = a.remoteLyrics[a.current]
	}
	a.player.Set(&nativePlayback{Track: t, Position: a.p.position.Seconds(), Duration: a.p.activeDuration().Seconds(), Playing: a.p.playing, PlayMode: a.playMode(), Lyrics: lyrics, Problem: a.playErr})
}
func (a *nativeApp) playMode() string {
	switch a.prefs.PlayMode {
	case "single", "shuffle":
		return a.prefs.PlayMode
	default:
		return "loop"
	}
}
func (a *nativeApp) cyclePlayMode() {
	switch a.playMode() {
	case "loop":
		a.prefs.PlayMode = "single"
	case "single":
		a.prefs.PlayMode = "shuffle"
	default:
		a.prefs.PlayMode = "loop"
	}
	a.save()
	a.updatePlayer("")
	a.refresh()
}
func (a *nativeApp) sourceFor(id string) string {
	if strings.HasPrefix(id, "r:netease:") {
		return "netease"
	}
	return ""
}
func (a *nativeApp) advance(dir int, play, ended bool) {
	if len(a.queue) == 0 {
		a.p.set(false)
		a.updatePlayer("")
		return
	}
	if ended && a.playMode() == "single" {
		a.p.rewindSelected(play, true)
		a.updatePlayer("")
		return
	}
	if a.playMode() == "shuffle" && len(a.queue) > 1 {
		candidates := make([]string, 0, len(a.queue)-1)
		for _, id := range a.queue {
			if id != a.current && a.sourceFor(id) != "" {
				candidates = append(candidates, id)
			}
		}
		if len(candidates) > 0 {
			id := candidates[rand.IntN(len(candidates))]
			source := a.sourceFor(id)
			if a.assign(id, source, play, true) {
				if strings.HasPrefix(id, "r:netease:") {
					a.ensureNeteaseLyrics(id)
				}
				a.refresh()
				return
			}
			if strings.HasPrefix(id, "r:netease:") {
				a.playNeteaseTrack(id, false, dir)
				return
			}
		}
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
		source := a.sourceFor(id)
		if source == "" {
			continue
		}
		if a.assign(id, source, play, true) {
			if strings.HasPrefix(id, "r:netease:") {
				a.ensureNeteaseLyrics(id)
			}
			a.refresh()
			return
		}
		if strings.HasPrefix(id, "r:netease:") {
			a.playNeteaseTrack(id, false, dir)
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
	if strings.HasPrefix(id, "r:netease:") {
		a.playNeteaseTrack(id, true, 0)
		return
	}
	a.fail("暂不支持播放该曲目")
}
func (a *nativeApp) seek(f float64) {
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
		return
	}
	a.p.media(core.MediaCommand{Kind: core.MediaSeek, Position: time.Duration(f * float64(a.p.activeDuration()))})
}

func init() {
	tsx.RegisterFunctions("interlude/full", map[string]any{
		"readScreen":     func(cx *core.Scope) nativeScreen { return *fullKey.Use(cx).screen.Get() },
		"readPlayback":   func(cx *core.Scope) nativePlayback { return *fullKey.Use(cx).player.Get() },
		"nav":            func(cx *core.Scope, route string) { fullKey.Use(cx).navTo(route) },
		"tab":            func(cx *core.Scope, route string) { fullKey.Use(cx).tab(route) },
		"back":           func(cx *core.Scope) { fullKey.Use(cx).back() },
		"action":         func(cx *core.Scope, kind, id string) { fullKey.Use(cx).action(kind, id) },
		"submit":         func(cx *core.Scope, kind, text, extra string) { fullKey.Use(cx).submit(kind, text, extra) },
		"seek":           func(cx *core.Scope, fraction float64) { fullKey.Use(cx).seek(fraction) },
		"toggle":         func(cx *core.Scope) { fullKey.Use(cx).toggle() },
		"previous":       func(cx *core.Scope) { fullKey.Use(cx).p.media(core.MediaCommand{Kind: core.MediaPrevious}) },
		"next":           func(cx *core.Scope) { fullKey.Use(cx).p.media(core.MediaCommand{Kind: core.MediaNext}) },
		"keyboardHeight": func(cx *core.Scope) float64 { return float64(cx.Env().KeyboardHeight()) },
	})
}
