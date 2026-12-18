package main

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"rsc.io/qr"
)

func (a *nativeApp) resumeAuth() {
	if a.ncmSession.Valid() {
		a.verifyNeteaseSession()
	}
}

func (a *nativeApp) authorization(kind string) {
	switch kind {
	case "auth-start":
		a.startNeteaseQR()
	case "auth-status":
		a.pollNeteaseQR(true)
	case "auth-save-qr":
		a.saveAuthQR()
	case "auth-cancel":
		a.cancelNeteaseQR()
	case "auth-logout":
		a.logoutNetease()
	}
}

func authQR(raw string) string {
	code, e := qr.Encode(raw, qr.M)
	if e != nil {
		return ""
	}
	var b strings.Builder
	b.Grow(code.Size*code.Size + 8)
	b.WriteString(strconv.Itoa(code.Size))
	b.WriteByte(':')
	for y := 0; y < code.Size; y++ {
		for x := 0; x < code.Size; x++ {
			if code.Black(x, y) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	return b.String()
}

func accountAction(route string) string {
	switch route {
	case "cloud":
		return "netease-my"
	case "recommend":
		return "netease-recommend"
	case "daily":
		return "netease-daily"
	}
	return ""
}

func (a *nativeApp) reloadAccount(route string) {
	if route == "recommend" || (a.authStatus == "connected" && a.ncmSession.Valid()) {
		a.fetchAccount(accountAction(route), "")
	}
}

func (a *nativeApp) fetchAccount(kind, arg string) {
	if kind == "" || a.authBusy {
		return
	}
	if kind == "netease-recommend" || kind == "netease-playlist" || (a.ncmSession.Valid() && a.authStatus == "connected") {
		a.fetchNeteaseAccount(kind, arg)
		return
	}
	a.fail("请先登录网易云音乐")
}

func normalizeSearchFilter(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "netease", "bilibili", "youtube", "all":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "all"
	}
}

func sourceLabel(source string) string {
	switch source {
	case "netease":
		return "网易云"
	case "bilibili":
		return "B站"
	case "youtube":
		return "YouTube"
	default:
		return source
	}
}

func (a *nativeApp) resetSearch() {
	a.searchEpoch++
	a.searchBusy = false
	a.searchPending = 0
	a.searchErrs = nil
	a.searchRows = nil
	a.filter = "all"
}

func (a *nativeApp) search(raw, filter string, _ bool) {
	q := strings.TrimSpace(raw)
	if q == "" {
		a.fail("请输入歌曲名、歌手或关键词")
		return
	}
	if len([]rune(q)) > 100 {
		a.fail("搜索词过长")
		return
	}
	f := normalizeSearchFilter(filter)
	var sources []string
	if f == "all" {
		sources = []string{"netease", "bilibili", "youtube"}
	} else {
		sources = []string{f}
	}
	limit := 25
	if len(sources) > 1 {
		limit = 15
	}

	a.searchEpoch++
	epoch := a.searchEpoch
	a.searchRows = nil
	a.searchErrs = nil
	a.query, a.filter = q, f
	a.searchPending = len(sources)
	a.searchBusy = true
	a.problem = ""
	a.notice = ""
	if a.route == "search" {
		a.navTo("result")
	} else {
		a.route = "result"
	}
	a.refresh()

	sess := a.ncmSession
	for _, src := range sources {
		source := src
		go func() {
			var (
				items []nativeTrack
				err   error
			)
			switch source {
			case "netease":
				if a.ncm != nil {
					tracks, e := a.ncm.SearchSongs(a.ctx, sess, q, limit)
					err = e
					for _, t := range tracks {
						items = append(items, nativeTrack{
							ID:       "r:netease:" + t.ID,
							Title:    t.Title,
							Artist:   t.Artist,
							Source:   "netease",
							Note:     neteaseNote(t.Album),
							Seconds:  t.Duration,
							Playable: true,
							VIP:      t.VIP,
						})
					}
				}
			case "bilibili":
				if a.bili != nil {
					tracks, e := a.bili.SearchAudio(a.ctx, q, limit)
					err = e
					for _, t := range tracks {
						items = append(items, nativeTrack{
							ID:       "r:bilibili:" + t.BVID,
							Title:    t.Title,
							Artist:   t.Author,
							Source:   "bilibili",
							Note:     "B站",
							Seconds:  t.Duration,
							Playable: true,
						})
					}
				}
			case "youtube":
				if a.yt != nil {
					tracks, e := a.yt.SearchAudio(a.ctx, q, limit)
					err = e
					for _, t := range tracks {
						items = append(items, nativeTrack{
							ID:       "r:youtube:" + t.VideoID,
							Title:    t.Title,
							Artist:   t.Author,
							Source:   "youtube",
							Note:     "YouTube",
							Seconds:  t.Duration,
							Playable: true,
						})
					}
				}
			}
			a.cx.Post(func() {
				a.finishSourceSearch(epoch, q, f, source, items, err)
			})
		}()
	}
}

func neteaseNote(album string) string {
	if s := strings.TrimSpace(album); s != "" {
		return "网易云 · " + s
	}
	return "网易云音乐"
}

func (a *nativeApp) finishSourceSearch(epoch uint64, q, filter, source string, items []nativeTrack, err error) {
	if epoch != a.searchEpoch || a.query != q || a.filter != filter {
		return
	}
	for _, item := range items {
		a.remoteTrack[item.ID] = item
		if !slices.ContainsFunc(a.searchRows, func(e nativeTrack) bool { return e.ID == item.ID }) {
			a.searchRows = append(a.searchRows, item)
		}
	}
	if err != nil {
		label := sourceLabel(source)
		if !slices.Contains(a.searchErrs, label) {
			a.searchErrs = append(a.searchErrs, label)
		}
	}
	if a.searchPending > 0 {
		a.searchPending--
	}
	a.searchBusy = a.searchPending > 0

	if len(a.searchRows) > 0 {
		a.problem = ""
		if len(a.searchErrs) > 0 {
			a.notice = "部分来源暂不可用：" + strings.Join(a.searchErrs, "、")
		} else {
			a.notice = ""
		}
	} else if !a.searchBusy {
		if len(a.searchErrs) > 0 {
			if filter != "all" && err != nil {
				a.problem = err.Error()
			} else {
				a.problem = "暂无法连接 " + strings.Join(a.searchErrs, "、") + "，请检查网络后重试"
			}
		} else if a.route == "result" {
			a.route = "empty"
		}
	}
	a.refresh()
}

func (a *nativeApp) playRemoteTrack(id string, openPlayer bool, advanceDir int) {
	switch a.sourceFor(id) {
	case "netease":
		a.playNeteaseTrack(id, openPlayer, advanceDir)
	case "bilibili":
		a.playBilibiliTrack(id, openPlayer, advanceDir)
	case "youtube":
		a.playYouTubeTrack(id, openPlayer, advanceDir)
	default:
		a.fail("暂不支持播放该曲目")
	}
}

func (a *nativeApp) playBilibiliTrack(id string, openPlayer bool, advanceDir int) {
	bvid, ok := strings.CutPrefix(id, "r:bilibili:")
	if !ok || bvid == "" || a.bili == nil {
		return
	}
	if a.tryPlayCached(id, "bilibili", openPlayer) {
		return
	}
	a.playEpoch++
	epoch := a.playEpoch
	a.problem = ""
	a.notice = "正在获取 B 站音源…"
	a.refresh()
	go func() {
		st, err := a.bili.AudioURL(a.ctx, bvid)
		a.cx.Post(func() {
			if epoch != a.playEpoch {
				return
			}
			a.notice = ""
			if err != nil || st.URL == "" {
				msg := "暂时无法获取该 B 站音频流"
				if err != nil {
					msg = err.Error()
				}
				a.fail(msg)
				if advanceDir != 0 {
					a.p.set(false)
					a.updatePlayer(msg)
				}
				return
			}
			a.finishRemotePlay(id, "bilibili", st.URL, st.Ext, st.Headers, st.Duration, 45*time.Minute, openPlayer)
		})
	}()
}

func (a *nativeApp) playYouTubeTrack(id string, openPlayer bool, advanceDir int) {
	videoID, ok := strings.CutPrefix(id, "r:youtube:")
	if !ok || videoID == "" || a.yt == nil {
		return
	}
	if a.tryPlayCached(id, "youtube", openPlayer) {
		return
	}
	a.playEpoch++
	epoch := a.playEpoch
	a.problem = ""
	a.notice = "正在获取 YouTube 音源…"
	a.refresh()
	go func() {
		st, err := a.yt.AudioURL(a.ctx, videoID)
		a.cx.Post(func() {
			if epoch != a.playEpoch {
				return
			}
			a.notice = ""
			if err != nil || st.URL == "" {
				msg := "暂时无法获取该 YouTube 音频流"
				if err != nil {
					msg = err.Error()
				}
				a.fail(msg)
				if advanceDir != 0 {
					a.p.set(false)
					a.updatePlayer(msg)
				}
				return
			}
			a.finishRemotePlay(id, "youtube", st.URL, st.Ext, st.Headers, st.Duration, 30*time.Minute, openPlayer)
		})
	}()
}

func (a *nativeApp) tryPlayCached(id, source string, openPlayer bool) bool {
	if a.cache != nil {
		if _, cached := a.cache.Path(id); cached {
			if a.assign(id, source, true, true) {
				if openPlayer {
					a.navTo("player")
				}
				a.updatePlayer("")
				a.refresh()
				return true
			}
		}
	}
	if st, cached := a.remoteURL[id]; cached && st.url != "" && time.Now().Before(st.expires) {
		if a.assign(id, source, true, true) {
			a.cacheRemoteTrack(id, st.url, st.ext, st.headers)
			if openPlayer {
				a.navTo("player")
			}
			a.updatePlayer("")
			a.refresh()
			return true
		}
	}
	return false
}

func (a *nativeApp) finishRemotePlay(id, source, rawURL, ext string, headers map[string]string, dur int, ttl time.Duration, openPlayer bool) {
	a.remoteURL[id] = cachedNeteaseStream{
		url:     rawURL,
		ext:     ext,
		headers: headers,
		expires: time.Now().Add(ttl),
	}
	if t, exists := a.remoteTrack[id]; exists && dur > 0 && t.Seconds == 0 {
		t.Seconds = dur
		a.remoteTrack[id] = t
	}
	if !a.assign(id, source, true, true) {
		a.fail("无法开始播放这首音频")
		return
	}
	a.cacheRemoteTrack(id, rawURL, ext, headers)
	if openPlayer {
		a.navTo("player")
	}
	a.updatePlayer("")
	a.refresh()
}
