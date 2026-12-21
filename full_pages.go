package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/shenjing023/interlude/internal/source"
)

//go:embed nsgo.yaml
var embeddedNSGoYAML string

var cachedAppVersion = parseNSGoVersion(embeddedNSGoYAML)

func parseNSGoVersion(raw string) string {
	var ver, build string
	for _, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if v, ok := strings.CutPrefix(s, "version:"); ok {
			ver = strings.TrimSpace(v)
		} else if b, ok := strings.CutPrefix(s, "build_number:"); ok {
			build = strings.TrimSpace(b)
		}
	}
	if ver == "" {
		return ""
	}
	if build != "" {
		return fmt.Sprintf("v%s (%s)", ver, build)
	}
	return "v" + ver
}

func rowFor(id, label, note, action string) nativeRow {
	return nativeRow{ID: id, Label: label, Note: note, Action: action}
}
func formatCacheBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (a *nativeApp) collection(id string) (nativeCollection, bool) {
	if m, ok := a.remoteMix[id]; ok {
		return m, true
	}
	return nativeCollection{}, false
}
func (a *nativeApp) list(id string) {
	m, ok := a.collection(id)
	if !ok {
		return
	}
	a.playlist = m.ID
	a.navTo("list")
	if strings.HasPrefix(m.ID, "r:") && len(m.Songs) == 0 {
		a.fetchAccount("netease-playlist", m.ID[2:])
	}
	a.refresh()
}
func (a *nativeApp) likeIDs() []string {
	out := slices.Clone(a.prefs.Likes)
	if p := a.pending; p != nil {
		out = without(out, p.id)
		if p.liked {
			out = append(out, p.id)
		}
	}
	return out
}
func (a *nativeApp) accountRows(route string) (rows []nativeRow, tracks []nativeTrack) {
	if a.authStatus != "connected" {
		if route != "recommend" {
			return []nativeRow{rowFor("login", "登录网易云音乐", "扫码同步个人歌单与推荐", "nav")}, nil
		}
		rows = append(rows, rowFor("login", "登录网易云音乐", "扫码解锁个性化每日推荐与完整歌单", "nav"))
	}
	for _, id := range a.remotePages[route] {
		if m, ok := a.remoteMix[id]; ok {
			r := rowFor(id, m.Name, m.Note, "list")
			r.Cover = m.Cover
			r.Badge = m.Badge
			rows = append(rows, r)
		}
		if t, ok := a.track(id); ok {
			tracks = append(tracks, t)
		}
	}
	return rows, tracks
}
func (a *nativeApp) refresh() {
	if a.screen == nil {
		return
	}
	queue := a.queueIDs()
	likes := a.likeIDs()
	p := a.problem
	n := a.notice
	s := nativeScreen{Route: a.route, ListID: a.playlist, ActiveTab: a.primaryTab(), Current: a.current, QueueSize: len(queue), QueueTitle: a.queueTitle(), QueueEditable: a.queueIsLikes(), HeartbeatActive: a.isHeartbeatQueue(), HeartbeatBusy: a.heartBusy, AppVersion: cachedAppVersion, Sheet: a.sheet, QueueOpen: a.sheet == "queue", PlayMode: a.playMode(), Prompt: a.prompt, Theme: a.theme, CanBack: len(a.nav) > 0, Selected: a.selected,
		Query: a.query, Filter: a.filter, Problem: p, Notice: n, Auth: a.authStatus, Handle: a.handle, QR: a.qr, LeftHand: a.prefs.LeftHand,
		SheetRows: []nativeRow{}, Rows: []nativeRow{}, Tracks: []nativeTrack{}, QueueTracks: []nativeTrack{}, SearchHistory: slices.Clone(a.prefs.SearchHistory)}
	switch a.sheet {
	case "queue":
		s.QueueTracks = a.tracks(queue)
	case "song":
		if t, ok := a.track(a.selected); ok {
			s.SheetTrack = t
			if a.fallbackFor == t.ID {
				s.Busy = a.fallbackBusy
				if a.fallbackBusy {
					s.SheetRows = []nativeRow{rowFor("fallback-loading", "正在搜索 B 站 / YouTube 完整版…", "按时长与原版度自动排序", "fallback-back")}
				} else if len(a.fallbackRows) == 0 {
					s.SheetRows = []nativeRow{
						rowFor(t.ID, "重新搜索替代音源", "暂未匹配到结果，可能是网络波动", "fallback-pick"),
						rowFor("fallback-back", "返回", "", "fallback-back"),
					}
				} else {
					s.SheetRows = append(slices.Clone(a.fallbackRows), rowFor("fallback-back", "返回", "", "fallback-back"))
				}
			} else {
				label := "立即播放"
				if t.ID == a.current {
					label = "打开正在播放"
				}
				like := "加入我喜欢"
				if t.Liked {
					like = "取消喜欢"
				}
				rows := []nativeRow{rowFor(t.ID, label, "", "play"), rowFor(t.ID, like, "", "favorite")}
				if strings.HasPrefix(t.ID, "r:netease:") {
					note := "从 B 站 / YouTube 匹配完整版"
					if pinned := a.pinnedFallback(t.ID); pinned != "" {
						if sk, _, ok := source.ParseID(pinned); ok && a.sources != nil {
							note = "当前：" + a.sources.Label(sk) + "代播 · 点此重选"
						}
					}
					rows = append(rows, rowFor(t.ID, "切换替代音源", note, "fallback-pick"))
				}
				s.SheetRows = rows
			}
		}
	case "login":
		s.Busy = a.authBusy
	}
	if f := a.message; f != nil {
		s.Feedback = f.text
		s.CanUndo = f.restore != nil
	}
	if len(queue) > 0 {
		i := slices.Index(queue, a.current)
		if i < 0 {
			for _, id := range queue {
				if t, ok := a.track(id); ok && a.canPlay(id) {
					s.NextTitle = t.Title
					break
				}
			}
		} else if len(queue) > 1 {
			for step := 1; step < len(queue); step++ {
				id := queue[(i+step)%len(queue)]
				if t, ok := a.track(id); ok && a.canPlay(id) {
					s.NextTitle = t.Title
					break
				}
			}
		}
	}
	switch a.route {
	case "home":
		s.Rows = []nativeRow{
			rowFor("likes", "我喜欢的音乐", fmt.Sprintf("%d 首", len(likes)), "nav"),
			rowFor("daily", "每日推荐", "", "nav-account"),
			rowFor("recommend", "推荐歌单", "", "nav-account"),
			rowFor("cloud", "我的网易云歌单", "", "nav-account"),
		}
	case "list":
		if m, ok := a.collection(a.playlist); ok {
			s.Playlist = m.Name
			s.Tracks = a.tracks(m.Songs)
			s.LoadedCount = len(m.Songs)
			s.TotalCount = max(m.TrackCount, len(m.TrackIDs), len(m.Songs))
			s.HasMore = len(m.TrackIDs) > len(m.Songs)
			s.LoadMoreErr = m.PageErr
			s.LoadMoreBusy = a.account != nil && a.account.IsRequestBusy("netease-playlist-more", strings.TrimPrefix(m.ID, "r:"))
			if m.SpecialType == 5 && len(m.Songs) > 0 {
				if a.isHeartbeatQueue() {
					s.Rows = []nativeRow{rowFor(m.ID, "退出心动模式", "恢复常规歌单播放队列", "heartbeat-exit")}
				} else {
					s.Rows = []nativeRow{rowFor(m.ID, "开启心动模式", "基于红心歌曲智能混排相似新歌", "heartbeat")}
				}
			}
		}
		if a.sheet != "login" {
			s.Busy = a.account != nil && a.account.IsRequestBusy("netease-playlist", strings.TrimPrefix(a.playlist, "r:"))
		}
	case "likes":
		s.Tracks = a.tracks(likes)
	case "result":
		for _, r := range a.searchRows {
			if t, ok := a.track(r.ID); ok {
				s.Tracks = append(s.Tracks, t)
			}
		}
		if a.sheet != "login" {
			s.Busy = a.searchBusy
		}
	case "empty":
		if a.sheet != "login" {
			s.Busy = a.searchBusy
		}
	case "cloud", "recommend", "daily":
		s.Rows, s.Tracks = a.accountRows(a.route)
		if a.sheet != "login" {
			s.Busy = a.account != nil && a.account.IsRequestBusy(accountAction(a.route), "")
		}
	case "settings":
		login := "未登录"
		if s.Auth == "connected" {
			login = "已登录 · " + s.Handle
		}
		cacheNote := "默认上限 2 GB · 播放时自动缓存"
		if a.cache != nil {
			if count, total := a.cache.Stats(); count > 0 {
				s.CacheCount = count
				s.CacheSize = formatCacheBytes(total)
				cacheNote = fmt.Sprintf("已缓存 %d 首 · %s / 2 GB（点按清空）", count, s.CacheSize)
			}
		}
		s.Rows = []nativeRow{
			rowFor("login", "网易云音乐", login, "nav"),
			rowFor("cache", "音频缓存", cacheNote, "clear-cache"),
		}
		if a.prefsProtected {
			s.Rows = append(s.Rows, rowFor("prefs-recover", "恢复本地配置", "原配置文件异常，已保留原件；点按备份原文件并恢复保存功能", "prefs-recover"))
		}
	}
	if s.Tracks == nil {
		s.Tracks = []nativeTrack{}
	}
	if s.Rows == nil {
		s.Rows = []nativeRow{}
	}
	if s.SheetRows == nil {
		s.SheetRows = []nativeRow{}
	}
	if s.QueueTracks == nil {
		s.QueueTracks = []nativeTrack{}
	}
	if s.SearchHistory == nil {
		s.SearchHistory = []string{}
	}
	a.screen.Set(&s)
}
func (a *nativeApp) action(kind, id string) {
	a.notice = ""
	a.problem = ""
	if slices.Contains([]string{"play-list", "play-likes"}, kind) && !a.commitFavorite() {
		return
	}
	switch kind {
	case "undo":
		a.undo()
	case "dismiss":
		a.settleMessage()
		a.refresh()
	case "open-queue":
		a.openSheet("queue")
	case "close-queue", "close-sheet":
		a.closeSheet()
	case "search-filter":
		a.filter = normalizeSearchFilter(id)
		if strings.TrimSpace(a.query) != "" {
			a.search(a.query, a.filter, false)
			return
		}
		a.refresh()
	case "clear-search-history":
		a.clearSearchHistory()
	case "retry-search":
		a.search(a.query, a.filter, true)
	case "retry-play":
		a.playErr = ""
		a.retriedTrackID = ""
		if a.sourceFor(a.current) != "" {
			delete(a.remoteURL, a.current)
			a.playRemoteTrack(a.current, false, 0)
			return
		}
		a.p.set(true)
		a.updatePlayer("")
	case "nav":
		a.navTo(id)
	case "tab":
		a.tab(id)
	case "nav-account":
		if slices.Contains([]string{"cloud", "recommend", "daily"}, id) {
			a.navTo(id)
			a.reloadAccount(id, false)
		}
	case "list":
		a.list(id)
	case "heartbeat":
		if a.isHeartbeatQueue() {
			a.stopHeartbeat()
		} else {
			a.startHeartbeat(id)
		}
	case "heartbeat-exit":
		a.stopHeartbeat()
	case "play-likes":
		a.clearPlayContext()
		for _, t := range a.likeIDs() {
			if a.canPlay(t) {
				a.settleMessage()
				a.selected = t
				a.playRemoteTrack(t, true, 0)
				return
			}
		}
		a.inform("还没有喜欢的歌曲", nil, nil)
	case "play-list":
		m, ok := a.collection(id)
		if !ok {
			return
		}
		for _, t := range m.Songs {
			if a.canPlay(t) {
				a.settleMessage()
				a.setPlaylistPlayContext(m)
				a.selected = t
				a.maybePrefetchPlaylistForPlayback(t)
				a.playRemoteTrack(t, true, 0)
				return
			}
		}
		a.fail("这张歌单没有可播放的曲目")
	case "play":
		if a.sheet == "queue" {
			a.sheet = ""
			if !a.canPlay(id) {
				a.inform("该曲目暂无网易云版权，无法播放", nil, nil)
				return
			}
			if id == a.current {
				if a.route != "player" {
					a.navTo("player")
				} else {
					a.refresh()
				}
				return
			}
			a.maybePrefetchPlaylistForPlayback(id)
			a.playRemoteTrack(id, a.route != "player", 0)
			a.refresh()
			return
		}
		wasSongSheet := a.sheet == "song"
		a.sheet = ""
		if id == a.current && wasSongSheet {
			a.navTo("player")
			return
		}
		a.play(id)
	case "song":
		if _, ok := a.track(id); ok {
			a.selected = id
			a.fallbackFor = ""
			a.fallbackBusy = false
			a.fallbackRows = nil
			a.openSheet("song")
		}
	case "now-song":
		a.selected = a.current
		a.fallbackFor = ""
		a.fallbackBusy = false
		a.fallbackRows = nil
		a.openSheet("song")
	case "fallback-pick":
		a.loadFallbackCandidates(id)
	case "fallback-use":
		a.applyFallback(a.selected, id)
	case "fallback-clear":
		a.applyFallback(a.selected, "")
	case "fallback-back":
		a.fallbackFor = ""
		a.fallbackBusy = false
		a.fallbackRows = nil
		a.refresh()
	case "favorite":
		if a.sheet == "song" {
			a.sheet = ""
		}
		a.favorite(id)
	case "now-like":
		a.favorite(a.current)
	case "play-mode":
		a.cyclePlayMode()
	case "dequeue":
		if a.queueIsLikes() {
			a.favorite(id)
		}
	case "account-reload":
		a.reloadAccount(id, true)
	case "list-reload":
		if strings.HasPrefix(a.playlist, "r:") {
			a.fetchAccount("netease-playlist", a.playlist[2:])
		}
	case "list-more":
		target := id
		if target == "" {
			target = a.playlist
		}
		if strings.HasPrefix(target, "r:") {
			a.fetchNeteasePlaylistMore(target[2:])
		}
	case "load-lyrics":
		if a.current != "" {
			a.ensureLyricsFor(a.current)
		}
	case "clear-cache":
		if a.cache != nil {
			if count, _ := a.cache.Stats(); count > 0 {
				if err := a.cache.Clear(); err != nil {
					a.fail("清空音频缓存失败")
				} else {
					a.inform("已清空音频缓存", nil, nil)
				}
			} else {
				a.inform("当前没有已缓存的音频", nil, nil)
			}
		}
	case "prefs-recover":
		a.recoverProtectedPrefs()
	case "hand":
		if id != "right" && id != "left" {
			return
		}
		old := a.prefs.LeftHand
		a.prefs.LeftHand = id == "left"
		if !a.save() {
			a.prefs.LeftHand = old
		}
		a.refresh()
	case "auth-start", "auth-status", "auth-save-qr", "auth-cancel", "auth-logout":
		a.authorization(kind)
	}
}
func (a *nativeApp) submit(kind, text, ext string) {
	switch kind {
	case "search":
		a.search(text, ext, false)
	}
}
