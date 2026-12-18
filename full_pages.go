package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/shenjing023/interlude/internal/catalog"
)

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
	for _, m := range a.prefs.Mixes {
		if m.ID == id {
			return m, true
		}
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
func (a *nativeApp) mixRows() []nativeRow {
	rows := make([]nativeRow, 0, len(a.prefs.Mixes))
	for _, m := range a.prefs.Mixes {
		rows = append(rows, rowFor(m.ID, m.Name, strconv.Itoa(len(a.tracks(m.Songs)))+" 首", "list"))
	}
	return rows
}
func (a *nativeApp) accountRows(route string) (rows []nativeRow, tracks []nativeTrack) {
	if a.authStatus != "connected" {
		return []nativeRow{rowFor("login", "登录网易云音乐", "扫码同步个人歌单与推荐", "nav")}, nil
	}
	for _, id := range a.remotePages[route] {
		if m, ok := a.remoteMix[id]; ok {
			rows = append(rows, rowFor(id, m.Name, m.Note, "list"))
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
	p := a.problem
	n := a.notice
	s := nativeScreen{Route: a.route, ListID: a.playlist, ActiveTab: a.primaryTab(), Current: a.current, QueueSize: len(a.queue), Sheet: a.sheet, QueueOpen: a.sheet == "queue", PlayMode: a.playMode(), Prompt: a.prompt, Theme: a.theme, CanBack: len(a.nav) > 0, Random: a.prefs.Fixed == "", Selected: a.selected,
		Query: a.query, Filter: a.filter, Problem: p, Notice: n, Auth: a.authStatus, Handle: a.handle, QR: a.qr, LeftHand: a.prefs.LeftHand,
		SheetRows: []nativeRow{}, Rows: []nativeRow{}, Tracks: []nativeTrack{}, QueueTracks: []nativeTrack{}}
	switch a.sheet {
	case "queue":
		s.QueueTracks = a.tracks(a.queue)
	case "song":
		if t, ok := a.track(a.selected); ok {
			s.SheetTrack = t
			label := "立即播放"
			if t.ID == a.current {
				label = "打开正在播放"
			}
			like := "加入我喜欢"
			if t.Liked {
				like = "取消喜欢"
			}
			s.SheetRows = []nativeRow{rowFor(t.ID, label, "", "play"), rowFor(t.ID, like, "", "favorite")}
			if t.ID != a.current && a.sourceFor(t.ID) != "" {
				s.SheetRows = append(s.SheetRows, rowFor(t.ID, "下一首播放", "不打断当前歌曲", "play-next"))
				if !slices.Contains(a.queue, t.ID) {
					s.SheetRows = append(s.SheetRows, rowFor(t.ID, "加入队尾", "", "enqueue"))
				}
			}
			s.SheetRows = append(s.SheetRows, rowFor("add", "添加到自建歌单", "", "nav"))
		}
	case "add":
		if t, ok := a.track(a.selected); ok {
			s.SheetTrack = t
		}
		for _, m := range a.prefs.Mixes {
			r := rowFor(m.ID, m.Name, fmt.Sprintf("%d / 50 首", len(a.tracks(m.Songs))), "add-to")
			r.On = slices.Contains(m.Songs, a.selected)
			if r.On {
				r.Note = "已在歌单中"
			}
			s.SheetRows = append(s.SheetRows, r)
		}
	case "login":
		s.Busy = a.authBusy
	}
	if f := a.message; f != nil {
		s.Feedback = f.text
		s.CanUndo = f.restore != nil
	}
	if len(a.queue) > 1 {
		i := slices.Index(a.queue, a.current)
		for n := 1; n < len(a.queue); n++ {
			id := a.queue[(i+n)%len(a.queue)]
			if t, ok := a.track(id); ok && a.sourceFor(id) != "" {
				s.NextTitle = t.Title
				break
			}
		}
	}
	switch a.route {
	case "home":
		s.Rows = []nativeRow{
			rowFor("likes", "我喜欢的音乐", fmt.Sprintf("%d 首", len(a.likeIDs())), "nav"),
			rowFor("recent", "最近播放", fmt.Sprintf("%d 首", len(a.tracks(a.prefs.Recent))), "nav"),
			rowFor("daily", "每日推荐", "", "nav-account"),
			rowFor("recommend", "推荐歌单", "", "nav-account"),
			rowFor("cloud", "我的网易云歌单", "", "nav-account"),
		}
		s.Rows = append(s.Rows, a.mixRows()...)
	case "list":
		if m, ok := a.collection(a.playlist); ok {
			s.Playlist = m.Name
			if s.Notice == "" {
				s.Notice = m.Note
			}
			s.Tracks = a.tracks(m.Songs)
			if len(s.Tracks) > 0 {
				s.Rows = []nativeRow{rowFor(m.ID, "播放全部", "按当前歌单顺序播放", "play-list")}
			}
		}
		if a.sheet != "login" {
			s.Busy = a.authBusy
		}
	case "likes":
		s.Tracks = a.tracks(a.likeIDs())
	case "recent":
		s.Tracks = a.tracks(a.prefs.Recent)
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
		if a.authStatus == "connected" {
			s.Rows = append(s.Rows, rowFor(a.route, "刷新列表", "", "account-reload"))
		}
		if a.sheet != "login" {
			s.Busy = a.authBusy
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
	a.screen.Set(&s)
}
func (a *nativeApp) action(kind, id string) {
	a.notice = ""
	a.problem = ""
	if slices.Contains([]string{"play-list", "enqueue", "play-next", "dequeue", "clear-recent", "add-to"}, kind) && !a.commitFavorite() {
		return
	}
	switch kind {
	case "commands":
		a.showCommands()
	case "undo":
		a.undo()
	case "dismiss":
		a.settleMessage()
		a.refresh()
	case "open-queue":
		a.openSheet("queue")
	case "close-queue", "close-sheet":
		a.closeSheet()
	case "retry-search":
		a.search(a.query, a.filter, false)
	case "retry-play":
		a.playErr = ""
		if strings.HasPrefix(a.current, "r:netease:") {
			delete(a.remoteURL, a.current)
			a.playNeteaseTrack(a.current, false, 0)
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
			a.reloadAccount(id)
		}
	case "list":
		a.list(id)
	case "play-list":
		m, ok := a.collection(id)
		if !ok {
			return
		}
		queue := make([]string, 0, len(m.Songs))
		for _, t := range m.Songs {
			if strings.HasPrefix(t, "r:netease:") {
				queue = append(queue, t)
			}
		}
		if len(queue) == 0 {
			a.fail("这张歌单没有可播放的曲目")
			return
		}
		a.settleMessage()
		a.queue = queue
		a.selected = queue[0]
		a.playNeteaseTrack(queue[0], true, 0)
	case "play":
		if a.sheet == "queue" {
			a.sheet = ""
			a.sheetFrom = ""
			if id == a.current {
				if a.route != "player" {
					a.navTo("player")
				} else {
					a.refresh()
				}
				return
			}
			a.playNeteaseTrack(id, a.route != "player", 0)
			a.refresh()
			return
		}
		wasSongSheet := a.sheet == "song"
		a.sheet = ""
		a.sheetFrom = ""
		if id == a.current && wasSongSheet {
			a.navTo("player")
			return
		}
		a.play(id)
	case "song":
		if _, ok := a.track(id); ok {
			a.selected = id
			a.openSheet("song")
		}
	case "now-song":
		a.selected = a.current
		a.openSheet("song")
	case "favorite":
		if a.sheet == "song" {
			a.sheet = ""
			a.sheetFrom = ""
		}
		a.favorite(id)
	case "now-like":
		a.favorite(a.current)
	case "play-mode":
		a.cyclePlayMode()
	case "enqueue", "play-next", "dequeue":
		if a.sheet == "song" {
			a.sheet = ""
			a.sheetFrom = ""
		}
		a.editQueue(kind, id)
	case "account-reload":
		a.reloadAccount(id)
	case "clear-cache":
		if a.cache != nil {
			if count, _ := a.cache.Stats(); count > 0 {
				if err := a.cache.Clear(); err != nil {
					a.fail("清空音频缓存失败")
				} else {
					a.notice = "已清空音频缓存"
					a.refresh()
				}
			} else {
				a.notice = "当前没有已缓存的音频"
				a.refresh()
			}
		}
	case "clear-recent":
		a.clearHistory()
	case "add-to":
		a.addToMix(id)
	case "theme":
		if _, ok := catalog.ThemeFor(catalog.Style(id)); ok {
			oldTheme, oldFixed := a.theme, a.prefs.Fixed
			a.prefs.Fixed = catalog.Style(id)
			a.theme = id
			if !a.save() {
				a.theme, a.prefs.Fixed = oldTheme, oldFixed
			}
			a.refresh()
		}
	case "random":
		oldTheme, oldFixed := a.theme, a.prefs.Fixed
		a.prefs.Fixed = ""
		t, err := catalog.Pick(catalog.Style(a.theme))
		if err == nil {
			a.theme = string(t.Key)
		}
		if !a.save() {
			a.theme, a.prefs.Fixed = oldTheme, oldFixed
		}
		a.refresh()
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
		if !a.command(text, ext) {
			a.search(text, ext, false)
		}
	case "create":
		name := strings.TrimSpace(text)
		if len([]rune(name)) == 0 || len([]rune(name)) > 30 {
			a.fail("歌单名需为 1–30 个字符")
			return
		}
		if len(a.prefs.Mixes) >= 24 {
			a.fail("本地歌单已达上限")
			return
		}
		if slices.ContainsFunc(a.prefs.Mixes, func(s nativeCollection) bool { return s.Name == name }) {
			a.fail("已有同名歌单")
			return
		}
		id := fmt.Sprintf("user:%d", len(a.prefs.Mixes)+1)
		m := nativeCollection{ID: id, Name: name, Note: "本地歌单"}
		fromAdd := a.sheetFrom == "add" && a.selected != ""
		if fromAdd {
			m.Songs = []string{a.selected}
		}
		a.prefs.Mixes = append(a.prefs.Mixes, m)
		if !a.save() {
			a.prefs.Mixes = a.prefs.Mixes[:len(a.prefs.Mixes)-1]
			a.refresh()
			return
		}
		a.sheet = ""
		a.sheetFrom = ""
		if fromAdd {
			a.inform("已创建歌单《"+name+"》并加入当前歌曲", nil, nil)
			return
		}
		a.list(id)
	}
}
