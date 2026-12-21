package main

import (
	"context"
	"encoding/json"
	"math"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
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
type nativeApp struct {
	cx                                 *core.Scope
	p                                  *controller
	screen                             *core.Signal[*nativeScreen]
	player                             *core.Signal[*nativePlayback]
	path, sessionPath, route, theme    string
	nav                                []nativeLocation
	message                            *feedback
	pending                            *pendingFavorite
	prompt                             int
	prefs                              nativePrefs
	cache                              *audiocache.Cache
	selected, playlist, current, query string
	playCtxTitle                       string
	playCtxListID                      string
	playCtxIDs                         []string
	filter                             string
	problem, notice, handle            string
	sheet                              string
	playErr, retriedTrackID            string
	loadingPlay, wasPlaying            bool
	resumeTrackID                      string
	resumePos                          time.Duration
	lastSessionSave                    time.Time
	lastSavedTrack                     string
	lastSavedPosSec                    float64
	searchEpoch, accountEpoch          uint64
	playArb                            state.PlayArbiter
	account                            *state.AccountScope
	prefsProtected                     bool
	heartEpoch                         uint64
	heartBusy                          bool
	heartPlaylistID                    string
	heartPrevTitle                     string
	heartPrevIDs                       []string
	fallbackEpoch                      uint64
	fallbackFor                        string
	fallbackBusy                       bool
	fallbackRows                       []nativeRow
	searchRows                         []nativeTrack
	searchPending                      int
	searchErrs                         []string
	searchBusy                         bool
	likedSet                           map[string]struct{}
	likedPtr                           *string
	likedLen                           int
	savedMap                           map[string]nativeTrack
	savedPtr                           *nativeTrack
	savedLen                           int
	searchCache                        map[string]cachedSearchResult
	accountCache                       map[string]time.Time
	prefetchInFlight                   map[string]bool
	prefetchTimer                      *time.Timer
	remoteTrack                        map[string]nativeTrack
	remoteMix                          map[string]nativeCollection
	remotePages                        map[string][]string
	remoteURL                          map[string]cachedNeteaseStream
	remoteLyrics                       map[string][]nativeLyric
	lyricsLoading                      map[string]bool
	sources                            *source.Registry
	ncm                                *netease.Client
	bili                               *bilibili.Client
	yt                                 *youtube.Client
	sessionMu                          sync.RWMutex
	ncmSession                         netease.Session
	ncmPath                            string
	secretStore                        core.Secrets
	ctx                                context.Context
	cancel                             context.CancelFunc
	authStatus, authKey, authURL, qr   string
	authExpires                        time.Time
	authBusy, pollBusy                 bool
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
	a := &nativeApp{cx: cx, route: "home", filter: "all", likedSet: map[string]struct{}{}, savedMap: map[string]nativeTrack{}, searchCache: map[string]cachedSearchResult{}, accountCache: map[string]time.Time{}, prefetchInFlight: map[string]bool{}, remoteTrack: map[string]nativeTrack{}, remoteMix: map[string]nativeCollection{}, remotePages: map[string][]string{}, remoteURL: map[string]cachedNeteaseStream{}, remoteLyrics: map[string][]nativeLyric{}, lyricsLoading: map[string]bool{}, ncm: netease.NewClient(), bili: bilibili.NewClient(), yt: youtube.NewClient()}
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
func (a *nativeApp) loadPrefs(path string) (bool, error) {
	if path == "" {
		return false, nil
	}
	saved, existed, err := state.ReadFile(path)
	if err != nil {
		a.prefsProtected = true
		a.problem = "配置文件读取失败，已保留原文件，请检查后恢复"
		return existed, err
	}
	if len(saved.Prefs) > 0 {
		var loaded nativePrefs
		if err := json.Unmarshal(saved.Prefs, &loaded); err != nil {
			a.prefsProtected = true
			a.problem = "配置文件解析失败，已保留原文件，请检查后恢复"
			return true, err
		}
		a.prefs = loaded
	}
	return existed, nil
}
func (a *nativeApp) save() bool {
	if a.path == "" {
		return true
	}
	if a.prefsProtected {
		a.notice = "原配置文件异常，已保留原文件，暂不覆盖写入"
		return false
	}
	b, err := json.Marshal(a.prefs)
	if err == nil && !state.ValidPrefs(b) {
		a.notice = "本地存储空间已满，未保存更改"
		return false
	}
	if err == nil {
		err = state.Write(a.path, state.Local{Prefs: b})
	}
	if err != nil {
		a.notice = "无法写入本地存储，请检查可用空间"
		return false
	}
	return true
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
func (a *nativeApp) rebuildPrefIndex() {
	likes := make(map[string]struct{}, len(a.prefs.Likes))
	for _, id := range a.prefs.Likes {
		likes[id] = struct{}{}
	}
	saved := make(map[string]nativeTrack, len(a.prefs.Saved))
	for _, t := range a.prefs.Saved {
		if t.ID != "" {
			saved[t.ID] = t
		}
	}
	a.likedSet = likes
	a.likedLen = len(a.prefs.Likes)
	if a.likedLen > 0 {
		a.likedPtr = &a.prefs.Likes[0]
	} else {
		a.likedPtr = nil
	}
	a.savedMap = saved
	a.savedLen = len(a.prefs.Saved)
	if a.savedLen > 0 {
		a.savedPtr = &a.prefs.Saved[0]
	} else {
		a.savedPtr = nil
	}
}
func (a *nativeApp) ensurePrefIndex() {
	var lp *string
	if len(a.prefs.Likes) > 0 {
		lp = &a.prefs.Likes[0]
	}
	var sp *nativeTrack
	if len(a.prefs.Saved) > 0 {
		sp = &a.prefs.Saved[0]
	}
	if lp != a.likedPtr || len(a.prefs.Likes) != a.likedLen || sp != a.savedPtr || len(a.prefs.Saved) != a.savedLen {
		a.rebuildPrefIndex()
	}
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
func (a *nativeApp) asset(id, provider string) (uri, ext string, headers map[string]string, ok bool) {
	if provider == "" || a.sourceFor(id) != provider {
		return "", "", nil, false
	}
	if a.cache != nil {
		if p, ok := a.cache.Path(id); ok {
			return p, "", nil, true
		}
	}
	st, ok := a.remoteURL[id]
	if !ok || st.url == "" || !time.Now().Before(st.expires) {
		return "", "", nil, false
	}
	return st.url, st.ext, st.headers, true
}
func (a *nativeApp) assign(id, source string, play, record bool) bool {
	t, ok := a.track(id)
	if !ok {
		return false
	}
	uri, ext, headers, ok := a.asset(id, source)
	if !ok {
		return false
	}
	if id != a.current {
		a.retriedTrackID = ""
	}
	if id != a.current || a.p.nativeItem == nil || a.p.nativeItem.uri != uri {
		startPos := time.Duration(0)
		if id == a.resumeTrackID && a.resumePos > 0 {
			startPos = a.resumePos
		}
		a.resumeTrackID = ""
		a.resumePos = 0
		a.p.closePlayer()
		a.p.position = startPos
		a.p.nativeItem = &playbackItem{uri: uri, title: t.Title, artist: t.Artist, album: "间奏", ext: ext, headers: headers, duration: time.Duration(t.Seconds) * time.Second}
	}
	a.playErr = ""
	a.current = id
	a.p.set(play)
	a.p.publish()
	a.updatePlayer("")
	a.saveSession(true)
	return true
}
func (a *nativeApp) updatePlayer(problem string) {
	if problem != "" {
		if a.current != "" && a.sourceFor(a.current) != "" && a.retriedTrackID != a.current {
			if a.p.nativeItem == nil || strings.HasPrefix(a.p.nativeItem.uri, "http") {
				a.retriedTrackID = a.current
				delete(a.remoteURL, a.current)
				a.playRemoteTrack(a.current, false, 0)
				return
			}
		}
		a.playErr = "无法播放这首音频"
	} else if a.p.playing && a.p.position > 0 && a.retriedTrackID == a.current {
		a.retriedTrackID = ""
	}
	t, _ := a.track(a.current)
	if q := a.remoteURL[a.current].quality; q != "" && !strings.Contains(t.Note, q) {
		if t.Note != "" {
			t.Note = t.Note + " · " + q
		} else {
			t.Note = q
		}
	}
	var lyrics []nativeLyric
	if strings.HasPrefix(a.current, "r:netease:") {
		lyrics = a.remoteLyrics[a.current]
	}
	loading := a.loadingPlay || (a.p.playing && a.p.buffering)
	dur := a.p.activeDuration().Seconds()
	if dur <= 0 && t.Seconds > 0 {
		dur = float64(t.Seconds)
	}
	a.player.Set(&nativePlayback{Track: t, Position: a.p.position.Seconds(), Duration: dur, Playing: a.p.playing, Loading: loading, LyricsLoading: a.lyricsLoading[a.current], PlayMode: a.playMode(), Lyrics: lyrics, Problem: a.playErr})
	if a.wasPlaying && !a.p.playing {
		a.saveSession(true)
	} else if a.p.playing && a.current != "" {
		a.saveSession(false)
	}
	a.wasPlaying = a.p.playing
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

func (a *nativeApp) pruneRemoteCaches() {
	const maxRemoteTracks = 600
	if len(a.remoteTrack) <= maxRemoteTracks {
		return
	}
	keep := make(map[string]struct{}, len(a.prefs.Likes)+len(a.playCtxIDs)+len(a.searchRows)+32)
	if a.current != "" {
		keep[a.current] = struct{}{}
	}
	for _, id := range a.prefs.Likes {
		keep[id] = struct{}{}
	}
	for _, id := range a.playCtxIDs {
		keep[id] = struct{}{}
	}
	for _, t := range a.searchRows {
		keep[t.ID] = struct{}{}
	}
	for _, ids := range a.remotePages {
		for _, id := range ids {
			keep[id] = struct{}{}
		}
	}
	if m, ok := a.remoteMix[a.playlist]; ok {
		for _, id := range m.Songs {
			keep[id] = struct{}{}
		}
	}
	for id := range a.remoteTrack {
		if _, ok := keep[id]; !ok {
			delete(a.remoteTrack, id)
			delete(a.remoteLyrics, id)
			delete(a.remoteURL, id)
		}
	}
}
func (a *nativeApp) queueIDs() []string {
	if len(a.playCtxIDs) > 0 {
		return a.playCtxIDs
	}
	return a.likeIDs()
}
func (a *nativeApp) queueTitle() string {
	if len(a.playCtxIDs) > 0 && a.playCtxTitle != "" {
		return a.playCtxTitle
	}
	return "我喜欢的音乐"
}
func (a *nativeApp) queueIsLikes() bool {
	return len(a.playCtxIDs) == 0
}
func (a *nativeApp) isHeartbeatQueue() bool {
	return len(a.playCtxIDs) > 0 && a.playCtxTitle == "心动模式"
}
const playlistPlaybackPrefetchRemaining = 10

func (a *nativeApp) clearPlayContext() {
	a.playCtxTitle = ""
	a.playCtxListID = ""
	a.playCtxIDs = nil
	a.saveSession(true)
}
func (a *nativeApp) setPlayContext(title string, ids []string) {
	a.playCtxTitle = strings.TrimSpace(title)
	a.playCtxListID = ""
	a.playCtxIDs = slices.Clone(ids)
	a.saveSession(true)
}
func (a *nativeApp) setPlaylistPlayContext(m nativeCollection) {
	a.playCtxTitle = strings.TrimSpace(m.Name)
	a.playCtxListID = m.ID
	a.playCtxIDs = slices.Clone(m.Songs)
	a.saveSession(true)
}
func (a *nativeApp) maybePrefetchPlaylistForPlayback(trackID string) {
	if a.playCtxListID == "" || !strings.HasPrefix(a.playCtxListID, "r:") || len(a.playCtxIDs) == 0 {
		return
	}
	m, ok := a.remoteMix[a.playCtxListID]
	if !ok || len(m.TrackIDs) <= len(m.Songs) || m.PageErr != "" {
		return
	}
	idx := slices.Index(a.playCtxIDs, trackID)
	if idx < 0 {
		return
	}
	if len(a.playCtxIDs)-1-idx <= playlistPlaybackPrefetchRemaining {
		a.fetchNeteasePlaylistMore(strings.TrimPrefix(a.playCtxListID, "r:"))
	}
}
func (a *nativeApp) canPlay(id string) bool {
	if a.sourceFor(id) == "" {
		return false
	}
	if a.pinnedFallback(id) != "" {
		return true
	}
	if t, ok := a.track(id); ok && !t.Playable {
		return false
	}
	return true
}
func (a *nativeApp) advance(dir int, play, ended bool) {
	if ended && a.playMode() == "single" {
		a.p.rewindSelected(play, true)
		a.updatePlayer("")
		return
	}
	queue := a.queueIDs()
	if len(queue) == 0 {
		a.p.set(false)
		a.updatePlayer("")
		return
	}
	if a.playMode() == "shuffle" {
		candidates := make([]string, 0, len(queue))
		for _, id := range queue {
			if (id != a.current || len(queue) == 1) && a.canPlay(id) {
				candidates = append(candidates, id)
			}
		}
		if len(candidates) > 0 {
			id := candidates[rand.IntN(len(candidates))]
			if id == a.current {
				a.p.rewindSelected(play, ended)
				a.updatePlayer("")
				return
			}
			a.maybePrefetchPlaylistForPlayback(id)
			src := a.sourceFor(id)
			if a.assign(id, src, play, true) {
				a.playArb.Invalidate()
				a.loadingPlay = false
				a.notice = ""
				a.ensureLyricsFor(id)
				a.refresh()
				return
			}
			a.playRemoteTrack(id, false, dir)
			return
		}
	}
	at := slices.Index(queue, a.current)
	for n := 0; n < len(queue); n++ {
		at = nextIndex(at, dir, len(queue))
		id := queue[at]
		if id == a.current {
			a.p.rewindSelected(play, ended)
			a.updatePlayer("")
			return
		}
		if !a.canPlay(id) {
			continue
		}
		a.maybePrefetchPlaylistForPlayback(id)
		src := a.sourceFor(id)
		if a.assign(id, src, play, true) {
			a.playArb.Invalidate()
			a.loadingPlay = false
			a.notice = ""
			a.ensureLyricsFor(id)
			a.refresh()
			return
		}
		a.playRemoteTrack(id, false, dir)
		return
	}
	a.p.set(false)
	a.updatePlayer("")
}
func (a *nativeApp) play(id string) {
	t, ok := a.track(id)
	if !ok {
		return
	}
	if !t.Playable && a.pinnedFallback(id) == "" {
		a.inform("该曲目暂无网易云版权，可在「更多」中切换替代音源", nil, nil)
		return
	}
	switch a.route {
	case "daily":
		a.setPlayContext("每日推荐", a.remotePages["daily"])
	case "list":
		if m, ok := a.collection(a.playlist); ok && len(m.Songs) > 0 {
			a.setPlaylistPlayContext(m)
		}
	case "likes", "search", "result":
		a.clearPlayContext()
	}
	if id != a.current {
		a.resumeTrackID = ""
		a.resumePos = 0
	}
	a.selected = id
	a.maybePrefetchPlaylistForPlayback(id)
	if a.sourceFor(id) != "" {
		a.playRemoteTrack(id, true, 0)
		return
	}
	a.fail("暂不支持播放该曲目")
}
func (a *nativeApp) seek(f float64) {
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
		return
	}
	dur := a.p.activeDuration()
	if dur <= 0 && a.current != "" {
		if t, ok := a.track(a.current); ok && t.Seconds > 0 {
			dur = time.Duration(t.Seconds) * time.Second
		}
	}
	if dur <= 0 {
		return
	}
	pos := time.Duration(f * float64(dur))
	if a.p.nativeItem == nil && a.current != "" {
		a.p.position = pos
		a.resumeTrackID = a.current
		a.resumePos = pos
		a.updatePlayer("")
		a.saveSession(true)
		return
	}
	a.p.media(core.MediaCommand{Kind: core.MediaSeek, Position: pos})
	a.saveSession(true)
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
