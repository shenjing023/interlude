package main

import (
	"context"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/shenjing023/interlude/internal/audiocache"
	"github.com/shenjing023/interlude/internal/bilibili"
	"github.com/shenjing023/interlude/internal/netease"
	"github.com/shenjing023/interlude/internal/source"
	"github.com/shenjing023/interlude/internal/state"
	"github.com/shenjing023/interlude/internal/youtube"
)

var (
	fullUI  = compiler.App(uiSource, "nativeui/FullApp.tsx")
	fullKey = core.NewKey[*nativeApp]("interlude.nativeApp", nil)
)

type hiddenScrollbar struct{}

func (hiddenScrollbar) Scrollbar(_ *core.Scope, _ *core.Ref, _ bool) core.Node {
	return core.View{}
}

// One navigation stack and one player are used by all themes, offline and connected.
var nativeRoutes = []string{
	"home", "list", "likes", "search", "result", "empty", "player",
	"settings", "cloud", "recommend", "daily",
}

type nativeTrack struct {
	ID, Title, Artist, Note, Source, Cover string
	Seconds, Art                           int
	Liked, Playable, VIP, Cached           bool
}
type nativeRow struct {
	ID, Label, Note, Action, Cover, Badge string
	On                                    bool
}
type nativeCollection struct {
	ID, Name, Note, Cover, Badge string
	SpecialType                  int
	TrackCount                   int
	TrackIDs                     []int64
	PageErr                      string
	Songs                        []string
}
type nativeScreen struct {
	ListID, ActiveTab, Feedback, Current, NextTitle, PlayMode, CacheSize, AppVersion   string
	QueueTitle                                                                         string
	Sheet                                                                              string
	CanUndo, QueueOpen, QueueEditable, HeartbeatActive, HeartbeatBusy                  bool
	HasMore, LoadMoreBusy                                                              bool
	LoadMoreErr                                                                        string
	LoadedCount, TotalCount                                                            int
	Prompt, QueueSize, CacheCount                                                      int
	Route, Theme, Problem, Query, Filter, Notice, Selected, Playlist, Auth, Handle, QR string
	CanBack, Busy, Random, LeftHand                                                    bool
	SheetTrack                                                                         nativeTrack
	SheetRows                                                                          []nativeRow
	Rows                                                                               []nativeRow
	Tracks                                                                             []nativeTrack
	QueueTracks                                                                        []nativeTrack
	SearchHistory                                                                      []string
}
type nativeLyric struct {
	Time float64
	Text string
}
type nativePlayback struct {
	Track              nativeTrack
	Position, Duration float64
	Playing, Loading   bool
	LyricsLoading      bool
	PlayMode           string
	Lyrics             []nativeLyric
	Problem            string
}
type accountSessionSnapshot = state.SessionSnapshot

type nativePrefs struct {
	PlayMode      string
	LeftHand      bool
	Likes         []string
	Saved         []nativeTrack
	SearchHistory []string
	Fallbacks     map[string]string `json:"fallbacks,omitempty"`
}

type searchState struct {
	query         string
	filter        string
	searchEpoch   uint64
	searchRows    []nativeTrack
	searchPending int
	searchErrs    []string
	searchBusy    bool
}

type fallbackState struct {
	fallbackEpoch uint64
	fallbackFor   string
	fallbackBusy  bool
	fallbackRows  []nativeRow
}

type heartState struct {
	heartEpoch      uint64
	heartBusy       bool
	heartPlaylistID string
	heartPrevTitle  string
	heartPrevIDs    []string
}

type authState struct {
	accountEpoch                     uint64
	sessionMu                        sync.RWMutex
	ncmSession                       netease.Session
	ncmPath                          string
	secretStore                      core.Secrets
	authStatus, authKey, authURL, qr string
	authExpires                      time.Time
	authBusy, pollBusy               bool
}

type nativeApp struct {
	cx                           *core.Scope
	p                            *controller
	screen                       *core.Signal[*nativeScreen]
	player                       *core.Signal[*nativePlayback]
	sessionPath, route, theme    string
	nav                          []nativeLocation
	message                      *feedback
	pending                      *pendingFavorite
	prompt                       int
	selected, playlist, current  string
	problem, notice, handle      string
	sheet                        string
	playArb                      state.PlayArbiter
	account                      *state.AccountScope
	sources                      *source.Registry
	ncm                          *netease.Client
	bili                         *bilibili.Client
	yt                           *youtube.Client
	ctx                          context.Context
	cancel                       context.CancelFunc

	prefsState
	queueState
	cacheState
	searchState
	fallbackState
	heartState
	authState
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
	a := &nativeApp{
		cx:          cx,
		route:       "home",
		ncm:         netease.NewClient(),
		bili:        bilibili.NewClient(),
		yt:          youtube.NewClient(),
		prefsState:  newPrefsState(),
		cacheState:  newCacheState(),
		searchState: searchState{filter: "all"},
	}
	a.ctx, a.cancel = context.WithCancel(context.Background())
	a.account = state.NewAccountScope(a.ctx, 0)
	a.sources = source.NewRegistry(
		source.NetEaseAdapter{Client: a.ncm, Session: a.currentSession},
		source.BilibiliAdapter{Client: a.bili},
		source.YouTubeAdapter{Client: a.yt},
	)
	a.screen = core.NewSignal(cx, &nativeScreen{})
	a.player = core.NewSignal(cx, &nativePlayback{})
	dir := cx.DataDir()
	prefsExisted := false
	var prefsErr error
	if dir != "" {
		a.path = filepath.Join(dir, "native-interlude.json")
		a.sessionPath = filepath.Join(dir, "playback-session.json")
		prefsExisted, prefsErr = a.loadPrefs(a.path)
		a.cache, _ = audiocache.Open(filepath.Join(dir, "audio-cache"), audiocache.DefaultMaxBytes)
		a.ncmPath = filepath.Join(dir, "netease-session.json")
	}
	a.rebuildPrefIndex()
	a.theme = "sun"
	if prefsErr == nil && !prefsExisted {
		a.save()
	}
	a.p = &controller{cx: cx, onState: a.updatePlayer, nativeAdvance: a.advance}
	a.restoreSession()
	cx.SetAppearance(core.AppearanceDark)
	cx.SetStatusBar(core.StatusBarSetting{Foreground: core.StatusBarLight})
	// Suppress native platform scrollbars globally across every Scroll/List view
	// by providing a non-nil empty custom scrollbar node (see NSGo scrolling architecture).
	cx.SetScrollbars(hiddenScrollbar{})
	cx.Cleanup(func() {
		if a.prefetchTimer != nil {
			a.prefetchTimer.Stop()
		}
		a.cancelAllCacheDownloads()
		a.saveSession(true)
		a.closeEdits()
		a.playArb.Close()
		if a.account != nil {
			a.account.Close()
		}
		a.cancel()
		a.p.closePlayer()
	})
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
	a.updatePlayer("")
	a.refresh()
	return a
}

func (a *nativeApp) currentSession() netease.Session {
	a.sessionMu.RLock()
	defer a.sessionMu.RUnlock()
	return a.ncmSession
}
func (a *nativeApp) setSession(s netease.Session) {
	a.sessionMu.Lock()
	a.ncmSession = s
	a.sessionMu.Unlock()
}
func (a *nativeApp) accountSnapshot() (state.SessionSnapshot, netease.Session) {
	if a.account == nil {
		a.account = state.NewAccountScope(a.ctx, a.currentSession().UserID)
	}
	return a.account.Snapshot(), a.currentSession()
}
func (a *nativeApp) resetAccountScope(s netease.Session) state.SessionSnapshot {
	a.setSession(s)
	if a.prefetchTimer != nil {
		a.prefetchTimer.Stop()
		a.prefetchTimer = nil
	}
	a.cancelAllCacheDownloads()
	clear(a.prefetchInFlight)
	clear(a.lyricsLoading)
	a.searchEpoch++
	a.heartEpoch++
	a.fallbackEpoch++
	if a.account == nil {
		a.account = state.NewAccountScope(a.ctx, s.UserID)
		return a.account.Snapshot()
	}
	return a.account.Reset(a.ctx, s.UserID)
}

func (a *nativeApp) openSheet(name string) {
	if !slices.Contains([]string{"queue", "song", "login"}, name) {
		return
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
	a.sheet = ""
	a.problem = ""
	a.notice = ""
	a.refresh()
}
func (a *nativeApp) navTo(route string) {
	if slices.Contains([]string{"song", "login"}, route) {
		a.openSheet(route)
		return
	}
	if !slices.Contains(nativeRoutes, route) || route == a.route {
		return
	}
	a.sheet = ""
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
	a.ensurePrefIndex()
	if t, ok := a.remoteTrack[id]; ok {
		_, t.Liked = a.likedSet[id]
		return t, true
	}
	if t, ok := a.savedMap[id]; ok {
		_, t.Liked = a.likedSet[id]
		return t, true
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
func (a *nativeApp) sourceFor(id string) string {
	srcKey, _, ok := source.ParseID(id)
	if !ok {
		return ""
	}
	if a.sources != nil {
		if _, exists := a.sources.Get(srcKey); exists {
			return srcKey
		}
	}
	return ""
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
