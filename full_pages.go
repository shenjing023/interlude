package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/demoflow"
	"github.com/shenjing023/interlude/internal/localmedia"
	"github.com/shenjing023/interlude/internal/sources"
)

func rowFor(id, label, note, action string) nativeRow {
	return nativeRow{ID: id, Label: label, Note: note, Action: action}
}
func (a *nativeApp) sourceRows() []nativeRow {
	if strings.HasPrefix(a.selected, "s:") || strings.HasPrefix(a.selected, "l:") {
		if _, ok := a.asset(a.selected, "local"); ok {
			return []nativeRow{rowFor("local", "本地音频", "无需联网，直接使用已导入或内置的音频", "pick")}
		}
	}

	if strings.HasPrefix(a.selected, "d:") {
		t, ok := demoflow.Lookup(a.selected[2:])
		if !ok {
			return nil
		}
		var rows []nativeRow
		for _, p := range []string{"netease", "bilibili", "youtube"} {
			if !a.allowed(p) {
				continue
			}
			switch t.From[p] {
			case demoflow.Play:
				rows = append(rows, rowFor(p, platformName(p), "演示来源 · 播放的是内置原创试听", "pick"))
			case demoflow.VIP:
				rows = append(rows, rowFor(p, platformName(p), "模拟会员限制 · 不能从此来源播放", "source-info"))
			}
		}
		// In the blocked state, no playable alternatives should be offered.
		if !slices.ContainsFunc(rows, func(r nativeRow) bool { return r.Action == "pick" }) {
			return nil
		}
		return rows
	}
	t, ok := a.track(a.selected)
	if !ok || !strings.HasPrefix(t.ID, "r:") {
		return nil
	}
	if t.Source == "youtube" && a.allowed("youtube") {
		return []nativeRow{rowFor(t.ID, "搜索结果来自 YouTube", "只有视频元数据，没有授权音频；不作为可播放来源", "source-info")}
	}
	if t.Source == "netease" && a.allowed("netease") {
		return []nativeRow{rowFor(t.ID, "网易云搜索结果", "正在浏览网易云曲目；当前服务未提供授权流", "source-info")}
	}
	return nil
}
func (a *nativeApp) collection(id string) (nativeCollection, bool) {
	if m, ok := a.remoteMix[id]; ok {
		return m, true
	}
	if id == "samples" {
		t, ok := catalog.ThemeFor(catalog.Style(a.theme))
		if !ok {
			return nativeCollection{}, false
		}
		m := nativeCollection{ID: id, Name: sampleName(a.theme), Note: "离线 · 间奏原创样例"}
		for _, i := range t.Order {
			m.Songs = append(m.Songs, fmt.Sprintf("s:%s:%d", t.Key, i))
		}
		return m, true
	}
	for _, m := range a.prefs.Mixes {
		if m.ID == id {
			return m, true
		}
	}
	if q, ok := strings.CutPrefix(id, "d:"); ok {
		c := demoflow.All()
		all := append(append(slices.Clone(c.Mine), c.Recommendations...), c.Daily)
		for _, x := range all {
			if x.ID != q {
				continue
			}
			m := nativeCollection{ID: id, Name: x.Title, Note: x.Note}
			for _, t := range x.Songs {
				m.Songs = append(m.Songs, "d:"+t)
			}
			return m, true
		}
	}
	return nativeCollection{}, false
}
func sampleName(theme string) string {
	switch catalog.Style(theme) {
	case catalog.Rewind:
		return "磁带 A 面"
	case catalog.Orbit:
		return "余辉环线"
	case catalog.Radio:
		return "夜间频段"
	case catalog.Coast:
		return "海边耳机"
	case catalog.Moon:
		return "月亮慢慢走"
	case catalog.Tape:
		return "橘色录音带"
	}
	return "海岸来信"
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
	for _, s := range a.local.Songs {
		if s.Liked {
			out = append(out, "l:"+s.ID)
		}
	}
	return out
}
func (a *nativeApp) mixRows() []nativeRow {
	rows := make([]nativeRow, 0, len(a.prefs.Mixes))
	for _, m := range a.prefs.Mixes {
		rows = append(rows, rowFor(m.ID, m.Name, strconv.Itoa(len(m.Songs))+" 首", "list"))
	}
	return rows
}
func (a *nativeApp) accountRows(route string) (rows []nativeRow, tracks []nativeTrack) {
	if a.prefs.Demo {
		d := demoflow.All()
		switch route {
		case "cloud":
			if !a.prefs.DemoSigned {
				return []nativeRow{rowFor("login", "先完成模拟扫码", "不需要填写真实账号", "nav")}, nil
			}
			for _, m := range d.Mine {
				rows = append(rows, rowFor("d:"+m.ID, m.Title, m.Note, "list"))
			}
		case "recommend":
			for _, m := range d.Recommendations {
				rows = append(rows, rowFor("d:"+m.ID, m.Title, m.Note, "list"))
			}
		case "daily":
			m, _ := a.collection("d:daily")
			tracks = a.tracks(m.Songs)
		}
		return rows, tracks
	}
	if !a.device.Valid() {
		return []nativeRow{rowFor("connection", "配置间奏服务", "正式模式需要获批服务", "nav")}, nil
	}
	if a.authStatus != "connected" {
		return []nativeRow{rowFor("login", "授权网易云音乐", "扫码须使用获批应用", "nav")}, nil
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
	s := nativeScreen{Route: a.route, Theme: a.theme, CanBack: len(a.nav) > 0, Demo: a.prefs.Demo, Configured: a.device.Valid(), Random: a.prefs.Fixed == "", Selected: a.selected,
		Query: a.query, Filter: a.filter, Problem: p, Notice: n, Auth: a.authStatus, Handle: a.handle, QR: a.qr, Server: a.device.URL, Confirmed: a.onlyVideo, HasMore: a.searchNext != "",
		Rows: []nativeRow{}, Tracks: []nativeTrack{}}
	if a.prefs.Demo {
		s.Auth = a.demoAuth
		s.Handle = ""
		s.QR = ""
	}
	if a.prefs.Demo && a.prefs.DemoSigned {
		s.Auth = "demo-connected"
		s.Handle = "演示账号"
	}
	switch a.route {
	case "home":
		s.Rows = append(s.Rows, rowFor("samples", sampleName(a.theme), "内置歌单 · 离线可播", "list"),
			rowFor("cloud", "我的网易云歌单", "个人歌单与收藏歌单", "nav-account"),
			rowFor("recommend", "推荐歌单", "从一张歌单开始", "nav-account"),
			rowFor("daily", "每日推荐", "今天听什么", "nav-account"),
			rowFor("likes", "我喜欢的音乐", "只收藏自己想留下的", "nav"),
			rowFor("recent", "最近播放", "继续上一次的节奏", "nav"),
			rowFor("create", "新建本地歌单", "无需登录", "nav"))
		s.Rows = append(s.Rows, a.mixRows()...)
		s.Tracks = a.tracks(a.prefs.Recent[:min(4, len(a.prefs.Recent))])
	case "list":
		if m, ok := a.collection(a.playlist); ok {
			s.Playlist = m.Name
			s.Notice = m.Note
			s.Tracks = a.tracks(m.Songs)
			if len(s.Tracks) > 0 {
				s.Rows = []nativeRow{rowFor(m.ID, "播放全部", "按当前歌单顺序播放", "play-list")}
			}
		}
		s.Busy = a.authBusy
	case "likes":
		s.Tracks = a.tracks(a.likeIDs())
	case "recent":
		s.Tracks = a.tracks(a.prefs.Recent)
	case "result":
		s.Tracks = a.searchRows
		s.Busy = a.searchBusy
	case "empty":
		s.Busy = a.searchBusy
	case "queue":
		s.Tracks = a.tracks(a.queue)
	case "source":
		s.Rows = a.sourceRows()
		s.Tracks = a.tracks([]string{a.selected})
	case "blocked":
		s.Tracks = a.tracks([]string{a.selected})
	case "fallback":
		s.Rows = []nativeRow{rowFor("player", "回到正在播放", "继续播放当前试听", "nav")}
		s.Tracks = a.tracks([]string{a.current})
	case "song":
		s.Tracks = a.tracks([]string{a.selected})
		s.Rows = []nativeRow{rowFor(a.selected, "播放或选择来源", "", "play"), rowFor(a.selected, "喜欢 / 取消喜欢", "", "favorite"), rowFor(a.selected, "加入播放队列", "", "enqueue"),
			rowFor("add", "添加到本地歌单", "", "nav"), rowFor("source", "查看来源", "", "sources")}
		if strings.HasPrefix(a.selected, "l:") {
			s.Rows = append(s.Rows, rowFor(a.selected, "从本地曲库移除", "需再次确认，不修改原文件", "remove-local"))
		}
	case "add":
		for _, m := range a.prefs.Mixes {
			s.Rows = append(s.Rows, rowFor(m.ID, m.Name, "添加选中的曲目", "add-to"))
		}
	case "local":
		s.Rows = []nativeRow{rowFor("import", "导入文件", "添加音频或从自有视频提取", "nav")}
		for _, x := range a.local.Songs {
			s.Tracks = append(s.Tracks, a.localTrack(x))
		}
		if a.local.ReadOnly() {
			s.Problem = localmedia.ErrLibraryReadOnly.Error()
		}
	case "import":
		s.Busy = a.importing
	case "cloud", "recommend", "daily":
		s.Rows, s.Tracks = a.accountRows(a.route)
		if !a.prefs.Demo && a.authStatus == "connected" {
			s.Rows = append(s.Rows, rowFor(a.route, "刷新列表", "从已授权服务更新", "account-reload"))
		}
		s.Busy = a.authBusy
	case "login":
		s.Busy = a.authBusy
	case "settings":
		s.Rows = []nativeRow{rowFor("login", "网易云授权", "扫码登录、查看状态或退出", "nav"), rowFor("plugins", "播放来源", "管理搜索与备选来源", "nav"),
			rowFor("connection", "连接间奏服务", "可选，用于正式搜索和网易云授权", "nav"), rowFor("local", "本地曲库", "导入、播放与收藏", "tab")}
		for _, t := range catalog.All() {
			r := rowFor(string(t.Key), t.Name, "立即预览并固定主题", "theme")
			r.On = string(t.Key) == a.theme
			s.Rows = append(s.Rows, r)
		}
	case "plugins":
		for _, x := range sources.Providers() {
			note := x.SearchHelp
			if a.prefs.Demo {
				note = "演示来源 · 没有访问真实平台"
			}
			if x.ID == "bilibili" && !a.prefs.Demo {
				note = "官方搜索页；不伪造 B 站音频授权"
			}
			r := rowFor(x.ID, x.Label, note, "plugin")
			r.On = a.allowed(x.ID)
			s.Rows = append(s.Rows, r)
		}
	}
	if s.Tracks == nil {
		s.Tracks = []nativeTrack{}
	}
	if s.Rows == nil {
		s.Rows = []nativeRow{}
	}
	a.screen.Set(&s)
}
func (a *nativeApp) action(kind, id string) {
	a.notice = ""
	switch kind {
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
			if p := a.sourceFor(t); p != "" {
				if _, ok := a.asset(t, p); ok {
					queue = append(queue, t)
				}
			}
		}
		if len(queue) == 0 {
			a.fail("这张歌单没有可在间奏播放的授权音频")
			return
		}
		a.queue = queue
		a.selected = queue[0]
		a.pick(a.sourceFor(queue[0]))
	case "play":
		if a.route == "queue" {
			p := a.sourceFor(id)
			if p != "" {
				a.selected = id
				a.pick(p)
				return
			}
		}
		a.play(id)
	case "song":
		if _, ok := a.track(id); ok {
			a.selected = id
			a.navTo("song")
			a.refresh()
		}
	case "select":
		if _, ok := a.track(id); ok {
			a.selected = id
			a.openSources()
			a.refresh()
		}
	case "now-song":
		a.selected = a.current
		a.navTo("song")
	case "now-source":
		a.selected = a.current
		a.openSources()
	case "favorite":
		a.favorite(id)
	case "now-like":
		a.favorite(a.current)
	case "pick":
		a.pick(id)
	case "sources":
		a.openSources()
	case "source-info":
		a.notice = "此条目没有可在间奏中播放的授权音频。"
		a.refresh()
	case "enqueue":
		if _, ok := a.track(id); ok {
			if p := a.sourceFor(id); p == "" {
				a.fail("这首曲目当前没有可用音源")
				return
			}
			if !slices.Contains(a.queue, id) {
				a.queue = append(a.queue, id)
			}
			a.notice = "已加入下一轮播放"
			a.refresh()
		}
	case "dequeue":
		a.queue = slices.DeleteFunc(a.queue, func(x string) bool { return x == id })
		a.refresh()
	case "account-reload":
		a.reloadAccount(id)
	case "clear-recent":
		a.prefs.Recent = nil
		a.save()
		a.refresh()
	case "add-to":
		for i := range a.prefs.Mixes {
			m := &a.prefs.Mixes[i]
			if m.ID == id && !slices.Contains(m.Songs, a.selected) && len(m.Songs) < 50 {
				if _, ok := a.track(a.selected); ok {
					m.Songs = append(m.Songs, a.selected)
					a.save()
				}
			}
			if m.ID == id {
				a.list(id)
				a.notice = "已加入歌单"
				a.refresh()
				return
			}
		}
	case "remove-local":
		if a.notice == "" && a.problem != "再次点击移除以确认；原文件不会受影响" {
			a.fail("再次点击移除以确认；原文件不会受影响")
			return
		}
		if a.importing {
			a.fail("文件正在导入，请稍候")
			return
		}
		if !strings.HasPrefix(id, "l:") {
			return
		}
		if err := a.local.Remove(id[2:]); err != nil {
			a.fail(localmedia.PublicError(err).Error())
			return
		}
		a.queue = slices.DeleteFunc(a.queue, func(x string) bool { return x == id })
		if a.current == id {
			a.p.stopCurrent()
			a.current = ""
			for _, next := range slices.Clone(a.queue) {
				if a.assign(next, a.sourceFor(next), false, false) {
					break
				}
			}
			if a.current == "" {
				theme, ok := catalog.ThemeFor(catalog.Style(a.theme))
				if ok {
					a.loadSamples(theme)
				}
			}
		}
		a.navTo("local")
	case "theme":
		if _, ok := catalog.ThemeFor(catalog.Style(id)); ok {
			a.prefs.Fixed = catalog.Style(id)
			a.theme = id
			a.save()
			a.refresh()
		}
	case "random":
		a.prefs.Fixed = ""
		t, err := catalog.Pick(catalog.Style(a.theme))
		if err == nil {
			a.theme = string(t.Key)
		}
		a.save()
		a.refresh()
	case "plugin":
		if !slices.Contains([]string{"netease", "youtube", "bilibili"}, id) {
			return
		}
		if a.allowed(id) {
			a.prefs.Disabled = append(a.prefs.Disabled, id)
		} else {
			a.prefs.Disabled = slices.DeleteFunc(a.prefs.Disabled, func(s string) bool { return s == id })
		}
		a.save()
		a.refresh()
	case "mode":
		a.prefs.Demo = id == "demo"
		a.searchEpoch++
		a.searchBusy = false
		a.save()
		a.refresh()
	case "import-confirm":
		a.onlyVideo = !a.onlyVideo
		a.refresh()
	case "import-audio":
		a.importFile(false)
	case "import-video":
		a.importFile(true)
	case "auth-start", "auth-status", "auth-scan", "auth-approve", "auth-cancel", "auth-logout", "auth-open":
		a.authorization(kind)
	case "page":
		a.search(a.query, a.filter, true)
	case "clear-connection":
		a.setConnection("", "", true)
	case "official-search":
		if a.allowed(id) && slices.Contains([]string{"youtube", "bilibili"}, id) {
			a.openWebsite(sources.OfficialSearch(id, a.query))
		}
	}
}
func (a *nativeApp) submit(kind, text, ext string) {
	switch kind {
	case "search":
		a.search(text, ext, false)
	case "connection":
		a.setConnection(text, ext, false)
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
		if slices.Contains(a.nav, "add") && a.selected != "" {
			m.Songs = []string{a.selected}
		}
		a.prefs.Mixes = append(a.prefs.Mixes, m)
		a.save()
		a.list(id)
	}
}
