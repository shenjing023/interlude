package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/shenjing023/interlude/internal/source"
	"rsc.io/qr"
)

func isAuthExpiredError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "失效") || strings.Contains(msg, "请先登录") || strings.Contains(msg, "未登录")
}

func friendlyError(err error, fallback string) string {
	if err == nil {
		return fallback
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "网络请求超时，请稍后重试"
	}
	var ne net.Error
	if errors.As(err, &ne) {
		if ne.Timeout() {
			return "网络请求超时，请稍后重试"
		}
		return "网络连接失败，请检查网络后重试"
	}
	msg := strings.TrimSpace(err.Error())
	low := strings.ToLower(msg)
	for _, kw := range []string{
		"dial tcp", "no such host", "network is unreachable", "connection refused",
		"connection reset", "broken pipe", "i/o timeout", "tls handshake", "eof",
		"client.timeout", "context deadline", "context canceled", "http:",
		"wsarecv", "wsasend", "connectex",
	} {
		if strings.Contains(low, kw) {
			if strings.Contains(low, "timeout") || strings.Contains(low, "deadline") {
				return "网络请求超时，请稍后重试"
			}
			return "网络连接失败，请检查网络后重试"
		}
	}
	if msg == "" {
		return fallback
	}
	return msg
}

func (a *nativeApp) resumeAuth() {
	if a.currentSession().Valid() {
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
	if route == "recommend" || (a.authStatus == "connected" && a.currentSession().Valid()) {
		a.fetchAccount(accountAction(route), "")
	}
}

func (a *nativeApp) fetchAccount(kind, arg string) {
	if kind == "" {
		return
	}
	if kind == "netease-recommend" || kind == "netease-playlist" || (a.currentSession().Valid() && a.authStatus == "connected") {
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

	snap, sess := a.accountSnapshot()
	searchCtx := source.WithNetEaseSession(snap.Ctx, sess)
	for _, src := range targets {
		provider := src
		go func() {
			found, err := provider.Search(searchCtx, q, limit)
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
				if !a.account.Matches(snap) {
					return
				}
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
				a.problem = friendlyError(err, "暂无法连接 "+strings.Join(a.searchErrs, "、")+"，请检查网络后重试")
			} else {
				a.problem = "暂无法连接 " + strings.Join(a.searchErrs, "、") + "，请检查网络后重试"
			}
		} else if a.route == "result" {
			a.route = "empty"
		}
	}
	a.refresh()
}

func (a *nativeApp) pinnedFallback(id string) string {
	if a.prefs.Fallbacks == nil {
		return ""
	}
	return strings.TrimSpace(a.prefs.Fallbacks[id])
}

func (a *nativeApp) saveFallback(neteaseID, fallbackID string) {
	neteaseID = strings.TrimSpace(neteaseID)
	fallbackID = strings.TrimSpace(fallbackID)
	if neteaseID == "" {
		return
	}
	if fallbackID == "" {
		if a.prefs.Fallbacks != nil {
			delete(a.prefs.Fallbacks, neteaseID)
			_ = a.save()
		}
		return
	}
	if a.prefs.Fallbacks == nil {
		a.prefs.Fallbacks = map[string]string{}
	}
	if a.prefs.Fallbacks[neteaseID] == fallbackID {
		return
	}
	if len(a.prefs.Fallbacks) >= 100 {
		for k := range a.prefs.Fallbacks {
			delete(a.prefs.Fallbacks, k)
			break
		}
	}
	a.prefs.Fallbacks[neteaseID] = fallbackID
	_ = a.save()
}

func (a *nativeApp) resolveWithFallback(parentCtx context.Context, id string, provider source.AudioSource, rawID string, track nativeTrack, pinned string) (source.Stream, string, error) {
	if parentCtx == nil {
		parentCtx = a.ctx
	}
	ctx, cancel := context.WithTimeout(parentCtx, 15*time.Second)
	defer cancel()
	target := source.Track{
		ID:      id,
		Title:   track.Title,
		Artist:  track.Artist,
		Seconds: track.Seconds,
		Source:  provider.Key(),
	}
	if provider.Key() == "netease" && pinned != "" && a.sources != nil {
		if fb, matched, ok := a.sources.ResolveFallback(ctx, target, "netease", pinned); ok {
			return fb, matched.ID, nil
		}
	}
	st, err := provider.Resolve(ctx, rawID)
	if provider.Key() == "netease" && a.sources != nil && (err != nil || st.URL == "" || st.Trial) {
		if fb, matched, ok := a.sources.ResolveFallback(ctx, target, "netease", ""); ok {
			return fb, matched.ID, nil
		}
	}
	return st, "", err
}

func (a *nativeApp) loadFallbackCandidates(id string) {
	t, ok := a.track(id)
	if !ok || a.sources == nil {
		return
	}
	a.fallbackEpoch++
	epoch := a.fallbackEpoch
	a.fallbackFor = id
	a.fallbackBusy = true
	a.fallbackRows = nil
	pinned := a.pinnedFallback(id)
	a.refresh()
	target := source.Track{
		ID:      id,
		Title:   t.Title,
		Artist:  t.Artist,
		Seconds: t.Seconds,
		Source:  "netease",
	}
	snap, sess := a.accountSnapshot()
	fbCtx := source.WithNetEaseSession(snap.Ctx, sess)
	go func() {
		cands := a.sources.MatchFallback(fbCtx, target, "netease", 5)
		a.cx.Post(func() {
			if epoch != a.fallbackEpoch || a.fallbackFor != id || !a.account.Matches(snap) {
				return
			}
			a.fallbackBusy = false
			rows := make([]nativeRow, 0, len(cands)+2)
			for _, c := range cands {
				meta := []string{c.SourceLabel}
				if strings.TrimSpace(c.Version) != "" {
					meta = append(meta, c.Version)
				}
				if strings.TrimSpace(c.Artist) != "" {
					meta = append(meta, c.Artist)
				}
				if c.Seconds > 0 {
					meta = append(meta, fmt.Sprintf("%d:%02d", c.Seconds/60, c.Seconds%60))
				}
				r := rowFor(c.ID, c.Title, strings.Join(meta, " · "), "fallback-use")
				r.On = c.ID == pinned
				rows = append(rows, r)
			}
			if pinned != "" {
				rows = append(rows, rowFor(id, "恢复网易云原音源", "取消固定的替代音源并清除缓存", "fallback-clear"))
			}
			a.fallbackRows = rows
			a.refresh()
		})
	}()
}

func (a *nativeApp) applyFallback(neteaseID, fallbackID string) {
	if neteaseID == "" {
		return
	}
	a.saveFallback(neteaseID, fallbackID)
	delete(a.remoteURL, neteaseID)
	if a.cache != nil {
		_ = a.cache.Delete(neteaseID)
	}
	a.sheet = ""
	a.fallbackFor = ""
	a.fallbackBusy = false
	a.fallbackRows = nil
	if fallbackID == "" {
		a.inform("已恢复网易云原音源", nil, nil)
		a.refresh()
		return
	}
	a.play(neteaseID)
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

	// Always invalidate prior in-flight play requests BEFORE checking cache so
	// "last play intent wins" holds even when switching from uncached A to cached B.
	snap, sess := a.accountSnapshot()
	epoch, playCtx := a.playArb.Begin(snap.Ctx)
	a.cancelStaleCacheDownloads(id, a.nextQueueTrackID())
	if a.tryPlayCached(id, provider, rawID, openPlayer) {
		a.loadingPlay = false
		a.notice = ""
		return
	}

	trackMeta, _ := a.track(id)
	pinned := a.pinnedFallback(id)
	a.problem = ""
	a.loadingPlay = true
	if srcKey == "netease" && (pinned != "" || trackMeta.VIP) {
		a.notice = "正在匹配完整版音源…"
	} else {
		a.notice = "正在获取" + provider.Label() + "音源…"
	}
	a.updatePlayer("")
	a.refresh()
	resolveCtx := source.WithNetEaseSession(playCtx, sess)
	go func() {
		st, matchedID, err := a.resolveWithFallback(resolveCtx, id, provider, rawID, trackMeta, pinned)
		a.cx.Post(func() {
			if !a.playArb.IsCurrent(epoch) || !a.account.Matches(snap) {
				return
			}
			a.loadingPlay = false
			a.notice = ""
			if err != nil || st.URL == "" {
				fallbackMsg := "暂时无法获取该" + provider.Label() + "音频流"
				msg := friendlyError(err, fallbackMsg)
				if err == nil && st.URL == "" {
					msg = fallbackMsg
				}
				if t, found := a.track(id); found && t.VIP && srcKey == "netease" && msg == fallbackMsg {
					msg = "该曲目为网易云 VIP 专享，未匹配到可用替代音源"
				}
				a.fail(msg)
				if advanceDir != 0 || a.route == "player" || a.current == id {
					a.playErr = msg
					a.p.set(false)
				}
				a.updatePlayer("")
				return
			}
			if matchedID != "" && matchedID != pinned {
				a.saveFallback(id, matchedID)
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
			if !st.trial && !st.noCache {
				a.scheduleCacheRemoteTrack(id, st.url, st.ext, st.headers)
			} else if st.trial {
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
		quality: st.Quality,
		headers: st.Headers,
		trial:   st.Trial,
		noCache: st.NoCache,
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
	if st.CanCache() {
		a.scheduleCacheRemoteTrack(id, st.URL, st.Ext, st.Headers)
	} else if st.Trial {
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
	trackMeta, _ := a.track(id)
	pinned := a.pinnedFallback(id)
	snap, sess := a.accountSnapshot()
	prefetchCtx := source.WithNetEaseSession(snap.Ctx, sess)
	go func() {
		st, matchedID, err := a.resolveWithFallback(prefetchCtx, id, provider, rawID, trackMeta, pinned)
		a.cx.Post(func() {
			if !a.account.Matches(snap) {
				return
			}
			delete(a.prefetchInFlight, id)
			if err != nil || st.URL == "" {
				return
			}
			if matchedID != "" && matchedID != pinned {
				a.saveFallback(id, matchedID)
			}
			ttl := st.TTL
			if ttl <= 0 {
				ttl = 20 * time.Minute
			}
			a.remoteURL[id] = cachedNeteaseStream{
				url:     st.URL,
				ext:     st.Ext,
				quality: st.Quality,
				headers: st.Headers,
				trial:   st.Trial,
				noCache: st.NoCache,
				expires: time.Now().Add(ttl),
			}
			if st.CanCache() {
				a.cacheRemoteTrack(id, st.URL, st.Ext, st.Headers)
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
	if a.lyricsLoading[id] {
		return
	}
	a.lyricsLoading[id] = true
	if a.current == id {
		a.updatePlayer("")
	}
	snap, sess := a.accountSnapshot()
	lyricCtx := source.WithNetEaseSession(snap.Ctx, sess)
	go func() {
		lines, err := lp.Lyrics(lyricCtx, rawID)
		var out []nativeLyric
		if err == nil {
			out = make([]nativeLyric, 0, len(lines))
			for _, l := range lines {
				out = append(out, nativeLyric{Time: l.Time, Text: l.Text})
			}
		}
		a.cx.Post(func() {
			if !a.account.Matches(snap) {
				return
			}
			delete(a.lyricsLoading, id)
			if err == nil {
				a.remoteLyrics[id] = out
			}
			if a.current == id {
				a.updatePlayer("")
			}
		})
	}()
}
