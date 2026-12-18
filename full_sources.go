package main

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/shenjing023/interlude/internal/source"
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

const (
	searchCacheTTL  = 60 * time.Second
	accountCacheTTL = 2 * time.Minute
)

type cachedSearchResult struct {
	tracks  []nativeTrack
	expires time.Time
}

func (a *nativeApp) reloadAccount(route string, force bool) {
	if !force && len(a.remotePages[route]) > 0 {
		if ts, ok := a.accountCache[route]; ok && time.Since(ts) < accountCacheTTL {
			return
		}
	}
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

func (a *nativeApp) resetSearch() {
	a.searchEpoch++
	a.searchBusy = false
	a.searchPending = 0
	a.searchErrs = nil
	a.searchRows = nil
	a.filter = "all"
}

func (a *nativeApp) recordSearchHistory(q string) {
	q = strings.TrimSpace(q)
	if q == "" {
		return
	}
	const maxSearchHistory = 10
	next := make([]string, 0, min(len(a.prefs.SearchHistory)+1, maxSearchHistory))
	next = append(next, q)
	for _, old := range a.prefs.SearchHistory {
		if strings.EqualFold(old, q) {
			continue
		}
		next = append(next, old)
		if len(next) >= maxSearchHistory {
			break
		}
	}
	a.prefs.SearchHistory = next
	a.save()
}

func (a *nativeApp) clearSearchHistory() {
	if len(a.prefs.SearchHistory) == 0 {
		return
	}
	a.prefs.SearchHistory = nil
	a.save()
	a.refresh()
}

func (a *nativeApp) search(raw, filter string, force bool) {
	q := strings.TrimSpace(raw)
	if q == "" {
		a.fail("请输入歌曲名、歌手或关键词")
		return
	}
	if len([]rune(q)) > 100 {
		a.fail("搜索词过长")
		return
	}
	f := a.sources.NormalizeFilter(filter)
	targets := a.sources.Targets(f)
	if len(targets) == 0 {
		a.fail("暂无可用音源")
		return
	}
	a.recordSearchHistory(q)
	cacheKey := f + "\x00" + strings.ToLower(q)
	if !force {
		if hit, ok := a.searchCache[cacheKey]; ok && time.Now().Before(hit.expires) {
			a.searchEpoch++
			a.query, a.filter = q, f
			a.searchRows = slices.Clone(hit.tracks)
			for _, item := range hit.tracks {
				a.remoteTrack[item.ID] = item
			}
			a.searchPending = 0
			a.searchBusy = false
			a.searchErrs = nil
			a.problem = ""
			a.notice = ""
			if a.route == "search" {
				a.navTo("result")
			} else {
				a.route = "result"
			}
			a.refresh()
			return
		}
	}
	limit := 25
	if len(targets) > 1 {
		limit = 15
	}

	a.searchEpoch++
	epoch := a.searchEpoch
	a.searchRows = nil
	a.searchErrs = nil
	a.query, a.filter = q, f
	a.searchPending = len(targets)
	a.searchBusy = true
	a.problem = ""
	a.notice = ""
	if a.route == "search" {
		a.navTo("result")
	} else {
		a.route = "result"
	}
	a.refresh()

	for _, src := range targets {
		provider := src
		go func() {
			found, err := provider.Search(a.ctx, q, limit)
			items := make([]nativeTrack, 0, len(found))
			for _, t := range found {
				items = append(items, nativeTrack{
					ID:       t.ID,
					Title:    t.Title,
					Artist:   t.Artist,
					Source:   t.Source,
					Cover:    t.CoverURL,
					Note:     t.Note,
					Seconds:  t.Seconds,
					Playable: t.Playable,
					VIP:      t.VIP,
				})
			}
			a.cx.Post(func() {
				a.finishSourceSearch(epoch, q, f, provider.Key(), items, err)
			})
		}()
	}
}

func (a *nativeApp) finishSourceSearch(epoch uint64, q, filter, srcKey string, items []nativeTrack, err error) {
	if epoch != a.searchEpoch || a.query != q || a.filter != filter {
		return
	}
	for _, item := range items {
		a.remoteTrack[item.ID] = item
		if !slices.ContainsFunc(a.searchRows, func(e nativeTrack) bool { return e.ID == item.ID }) {
			a.searchRows = append(a.searchRows, item)
		}
	}
	a.pruneRemoteCaches()
	if err != nil {
		label := a.sources.Label(srcKey)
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
			if !a.searchBusy {
				if len(a.searchCache) >= 24 {
					clear(a.searchCache)
				}
				a.searchCache[filter+"\x00"+strings.ToLower(q)] = cachedSearchResult{
					tracks:  slices.Clone(a.searchRows),
					expires: time.Now().Add(searchCacheTTL),
				}
			}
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
	srcKey, rawID, ok := source.ParseID(id)
	if !ok || a.sources == nil {
		a.fail("暂不支持播放该曲目")
		return
	}
	provider, exists := a.sources.Get(srcKey)
	if !exists {
		a.fail("暂不支持播放该曲目")
		return
	}
	if a.tryPlayCached(id, provider, rawID, openPlayer) {
		return
	}

	a.playEpoch++
	epoch := a.playEpoch
	a.problem = ""
	a.notice = "正在获取" + provider.Label() + "音源…"
	a.refresh()
	go func() {
		st, err := provider.Resolve(a.ctx, rawID)
		a.cx.Post(func() {
			if epoch != a.playEpoch {
				return
			}
			a.notice = ""
			if err != nil || st.URL == "" {
				msg := "暂时无法获取该" + provider.Label() + "音频流"
				if t, found := a.track(id); found && t.VIP && srcKey == "netease" {
					msg = "该曲目为网易云 VIP 专享，当前账号暂无播放权限"
				} else if err != nil {
					msg = err.Error()
				}
				a.fail(msg)
				if advanceDir != 0 {
					a.p.set(false)
					a.updatePlayer(msg)
				}
				return
			}
			ttl := st.TTL
			if ttl <= 0 {
				ttl = 20 * time.Minute
			}
			a.finishRemotePlay(id, provider, rawID, st, ttl, openPlayer)
		})
	}()
}

func (a *nativeApp) tryPlayCached(id string, provider source.AudioSource, rawID string, openPlayer bool) bool {
	srcKey := provider.Key()
	if a.cache != nil {
		if _, cached := a.cache.Path(id); cached {
			if a.assign(id, srcKey, true, true) {
				a.ensureLyrics(id, provider, rawID)
				if openPlayer {
					a.navTo("player")
				}
				a.updatePlayer("")
				a.refresh()
				a.schedulePrefetchNext()
				return true
			}
		}
	}
	if st, cached := a.remoteURL[id]; cached && st.url != "" && time.Now().Before(st.expires) {
		if a.assign(id, srcKey, true, true) {
			a.ensureLyrics(id, provider, rawID)
			if !st.trial {
				a.cacheRemoteTrack(id, st.url, st.ext, st.headers)
			} else {
				a.notice = "当前为 VIP 试听片段"
			}
			if openPlayer {
				a.navTo("player")
			}
			a.updatePlayer("")
			a.refresh()
			a.schedulePrefetchNext()
			return true
		}
	}
	return false
}

func (a *nativeApp) finishRemotePlay(id string, provider source.AudioSource, rawID string, st source.Stream, ttl time.Duration, openPlayer bool) {
	srcKey := provider.Key()
	a.remoteURL[id] = cachedNeteaseStream{
		url:     st.URL,
		ext:     st.Ext,
		headers: st.Headers,
		trial:   st.Trial,
		expires: time.Now().Add(ttl),
	}
	if t, exists := a.remoteTrack[id]; exists {
		if st.Duration > 0 && t.Seconds == 0 {
			t.Seconds = st.Duration
		}
		if st.Trial && !strings.Contains(t.Note, "试听") {
			t.Note = t.Note + " · 试听"
		}
		a.remoteTrack[id] = t
	}
	if !a.assign(id, srcKey, true, true) {
		a.fail("无法开始播放这首" + provider.Label() + "音频")
		return
	}
	a.ensureLyrics(id, provider, rawID)
	if !st.Trial {
		a.cacheRemoteTrack(id, st.URL, st.Ext, st.Headers)
	} else {
		a.notice = "当前为 VIP 试听片段"
	}
	if openPlayer {
		a.navTo("player")
	}
	a.updatePlayer("")
	a.refresh()
	a.schedulePrefetchNext()
}

func (a *nativeApp) nextQueueTrackID() string {
	queue := a.queueIDs()
	if len(queue) <= 1 {
		return ""
	}
	i := slices.Index(queue, a.current)
	if i < 0 {
		return ""
	}
	for step := 1; step < len(queue); step++ {
		id := queue[(i+step)%len(queue)]
		if id != a.current && a.canPlay(id) {
			return id
		}
	}
	return ""
}

func (a *nativeApp) schedulePrefetchNext() {
	if a.prefetchTimer != nil {
		a.prefetchTimer.Stop()
	}
	cur := a.current
	a.prefetchTimer = time.AfterFunc(1200*time.Millisecond, func() {
		a.cx.Post(func() {
			if a.current != cur || !a.p.playing {
				return
			}
			a.prefetchTrack(a.nextQueueTrackID())
		})
	})
}

func (a *nativeApp) prefetchTrack(id string) {
	if id == "" || a.sources == nil || a.prefetchInFlight[id] {
		return
	}
	srcKey, rawID, ok := source.ParseID(id)
	if !ok {
		return
	}
	provider, exists := a.sources.Get(srcKey)
	if !exists {
		return
	}
	a.ensureLyrics(id, provider, rawID)
	if a.cache != nil && a.cache.Has(id) {
		return
	}
	if st, cached := a.remoteURL[id]; cached && st.url != "" && time.Now().Before(st.expires) {
		return
	}
	a.prefetchInFlight[id] = true
	go func() {
		st, err := provider.Resolve(a.ctx, rawID)
		a.cx.Post(func() {
			delete(a.prefetchInFlight, id)
			if err != nil || st.URL == "" {
				return
			}
			ttl := st.TTL
			if ttl <= 0 {
				ttl = 20 * time.Minute
			}
			a.remoteURL[id] = cachedNeteaseStream{
				url:     st.URL,
				ext:     st.Ext,
				headers: st.Headers,
				trial:   st.Trial,
				expires: time.Now().Add(ttl),
			}
		})
	}()
}

func (a *nativeApp) ensureLyricsFor(id string) {
	if a.sources == nil {
		return
	}
	if srcKey, rawID, ok := source.ParseID(id); ok {
		if provider, exists := a.sources.Get(srcKey); exists {
			a.ensureLyrics(id, provider, rawID)
		}
	}
}

func (a *nativeApp) ensureLyrics(id string, provider source.AudioSource, rawID string) {
	lp, ok := provider.(source.LyricProvider)
	if !ok || rawID == "" {
		return
	}
	if _, exists := a.remoteLyrics[id]; exists {
		return
	}
	go func() {
		lines, err := lp.Lyrics(a.ctx, rawID)
		if err != nil {
			return
		}
		out := make([]nativeLyric, 0, len(lines))
		for _, l := range lines {
			out = append(out, nativeLyric{Time: l.Time, Text: l.Text})
		}
		a.cx.Post(func() {
			a.remoteLyrics[id] = out
			if a.current == id {
				a.updatePlayer("")
			}
		})
	}()
}
