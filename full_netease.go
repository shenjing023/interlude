package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/shenjing023/interlude/internal/netease"
	"rsc.io/qr"
)

const nativeNeteaseSessionKey = "netease-session-v1"

type cachedNeteaseStream struct {
	url     string
	ext     string
	quality string
	headers map[string]string
	trial   bool
	noCache bool
	expires time.Time
}

func (a *nativeApp) loadNeteaseSession() {
	if runtime.GOOS != "android" {
		if a.ncmPath != "" {
			if raw, err := os.ReadFile(a.ncmPath); err == nil {
				var s netease.Session
				if json.Unmarshal(raw, &s) == nil && s.Valid() {
					a.resetAccountScope(s)
				}
			}
		}
		return
	}
	store := a.cx.Secrets()
	a.secretStore = store
	go func() {
		raw, ok, err := store.Get(nativeNeteaseSessionKey)
		var s netease.Session
		if err != nil || !ok || json.Unmarshal([]byte(raw), &s) != nil || !s.Valid() {
			return
		}
		a.cx.Post(func() {
			if a.accountEpoch == 0 && !a.currentSession().Valid() {
				a.resetAccountScope(s)
				a.verifyNeteaseSession()
				a.refresh()
			}
		})
	}()
}

func (a *nativeApp) persistNeteaseSession(s netease.Session) error {
	if runtime.GOOS != "android" {
		if a.ncmPath == "" {
			return nil
		}
		if !s.Valid() {
			if err := os.Remove(a.ncmPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			return nil
		}
		b, err := json.Marshal(s)
		if err != nil {
			return err
		}
		return os.WriteFile(a.ncmPath, b, 0o600)
	}
	if !s.Valid() {
		return a.secretStore.Delete(nativeNeteaseSessionKey)
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return a.secretStore.Set(nativeNeteaseSessionKey, string(b))
}

func (a *nativeApp) verifyNeteaseSession() {
	sess := a.currentSession()
	if a.authBusy || !sess.Valid() || a.ncm == nil {
		return
	}
	a.authBusy = true
	a.problem = ""
	a.refresh()
	snap, _ := a.accountSnapshot()
	epoch := a.accountEpoch
	go func() {
		acc, err := a.ncm.Account(snap.Ctx, sess)
		a.cx.Post(func() {
			if epoch != a.accountEpoch || !a.account.Matches(snap) {
				return
			}
			a.authBusy = false
			if err != nil {
				if isAuthExpiredError(err) {
					a.resetAccountScope(netease.Session{})
					_ = a.persistNeteaseSession(netease.Session{})
					a.authStatus = "signed-out"
					a.handle = ""
					a.fail("网易云登录已失效，请重新扫码")
					return
				}
				// Preserve saved session on transient/offline network errors so opening
				// the app offline never logs the user out.
				a.authStatus = "connected"
				if sess.Nickname != "" {
					a.handle = sess.Nickname
				}
				a.refresh()
				return
			}
			prevUID := sess.UserID
			sess.UserID = acc.UserID
			sess.Nickname = acc.Nickname
			sess.VIPType = acc.VIPType
			if prevUID != acc.UserID {
				a.resetAccountScope(sess)
			} else {
				a.setSession(sess)
			}
			_ = a.persistNeteaseSession(sess)
			a.authStatus = "connected"
			a.handle = acc.Nickname
			a.refresh()
		})
	}()
}

func (a *nativeApp) startNeteaseQR() {
	if a.authBusy || a.ncm == nil {
		return
	}
	a.accountEpoch++
	epoch := a.accountEpoch
	a.authBusy = true
	a.pollBusy = false
	a.problem = ""
	a.notice = ""
	a.authKey = ""
	a.authURL = ""
	a.qr = ""
	a.refresh()
	go func() {
		key, qrURL, err := a.ncm.QRCreateKey(a.ctx)
		a.cx.Post(func() {
			if epoch != a.accountEpoch {
				return
			}
			a.authBusy = false
			if err != nil {
				a.fail(friendlyError(err, "暂时无法获取登录二维码，请稍后重试"))
				return
			}
			a.authKey = key
			a.authURL = qrURL
			a.qr = authQR(qrURL)
			a.authStatus = "waiting"
			a.authExpires = time.Now().Add(3 * time.Minute)
			a.refresh()
			a.scheduleNeteaseQRPoll(epoch, 3*time.Second)
		})
	}()
}

func (a *nativeApp) scheduleNeteaseQRPoll(epoch uint64, delay time.Duration) {
	if delay < 2*time.Second {
		delay = 2 * time.Second
	}
	if time.Now().Add(delay).After(a.authExpires) {
		return
	}
	time.AfterFunc(delay, func() {
		a.cx.Post(func() {
			if a.accountEpoch == epoch && a.sheet == "login" && (a.authStatus == "waiting" || a.authStatus == "scanned") {
				a.pollNeteaseQR(false)
			}
		})
	})
}

func (a *nativeApp) pollNeteaseQR(manual bool) {
	if a.ncm == nil || a.authKey == "" {
		if manual {
			a.fail("二维码已失效，请重新获取")
		}
		return
	}
	if time.Now().After(a.authExpires) {
		a.authStatus = "expired"
		a.authKey = ""
		a.authURL = ""
		a.qr = ""
		a.refresh()
		return
	}
	if a.authBusy || a.pollBusy {
		return
	}
	if manual {
		a.authBusy = true
		a.problem = ""
		a.refresh()
	} else {
		a.pollBusy = true
	}
	key, epoch := a.authKey, a.accountEpoch
	go func() {
		st, err := a.ncm.QRCheck(a.ctx, key)
		var acc netease.AccountInfo
		if err == nil && st.Status == "connected" {
			acc, err = a.ncm.Account(a.ctx, st.Session)
		}
		a.cx.Post(func() {
			if epoch != a.accountEpoch {
				return
			}
			a.authBusy = false
			a.pollBusy = false
			if err != nil {
				if manual {
					a.fail(friendlyError(err, "检查登录状态失败，请稍后重试"))
				} else {
					a.scheduleNeteaseQRPoll(epoch, 4*time.Second)
				}
				return
			}
			switch st.Status {
			case "waiting":
				a.authStatus = "waiting"
				if manual {
					a.notice = "等待扫码确认…"
					a.refresh()
				}
				a.scheduleNeteaseQRPoll(epoch, 3*time.Second)
			case "scanned":
				a.authStatus = "scanned"
				if st.Nickname != "" {
					a.handle = st.Nickname
				}
				a.notice = ""
				a.refresh()
				a.scheduleNeteaseQRPoll(epoch, 2*time.Second)
			case "expired":
				a.authStatus = "expired"
				a.authKey = ""
				a.authURL = ""
				a.qr = ""
				a.refresh()
			case "connected":
				sess := st.Session
				sess.UserID = acc.UserID
				sess.Nickname = acc.Nickname
				sess.VIPType = acc.VIPType
				if err := a.persistNeteaseSession(sess); err != nil {
					a.fail("无法安全保存登录状态")
					return
				}
				a.resetAccountScope(sess)
				a.authStatus = "connected"
				a.handle = acc.Nickname
				a.authKey = ""
				a.authURL = ""
				a.qr = ""
				a.heartBusy = false
				a.heartPlaylistID = ""
				a.heartPrevTitle = ""
				a.heartPrevIDs = nil
				a.accountCache = map[string]time.Time{}
				a.remoteMix = map[string]nativeCollection{}
				a.remoteTrack = map[string]nativeTrack{}
				a.remotePages = map[string][]string{}
				a.remoteURL = map[string]cachedNeteaseStream{}
				a.remoteLyrics = map[string][]nativeLyric{}
				a.notice = "已登录网易云音乐"
				a.refresh()
			}
		})
	}()
}

func (a *nativeApp) cancelNeteaseQR() {
	a.accountEpoch++
	a.authBusy = false
	a.pollBusy = false
	a.authKey = ""
	a.authURL = ""
	a.qr = ""
	a.authStatus = "signed-out"
	a.notice = ""
	a.problem = ""
	a.refresh()
}

func (a *nativeApp) logoutNetease() {
	if err := a.persistNeteaseSession(netease.Session{}); err != nil {
		a.fail("无法清除本地登录状态")
		return
	}
	a.accountEpoch++
	a.resetAccountScope(netease.Session{})
	a.playArb.Invalidate()
	a.loadingPlay = false
	a.heartBusy = false
	a.heartPlaylistID = ""
	a.heartPrevTitle = ""
	a.heartPrevIDs = nil
	a.authBusy = false
	a.pollBusy = false
	a.searchBusy = false
	a.authStatus = "signed-out"
	a.authKey = ""
	a.authURL = ""
	a.qr = ""
	a.handle = ""
	a.clearPlayContext()
	a.accountCache = map[string]time.Time{}
	a.remoteMix = map[string]nativeCollection{}
	a.remoteTrack = map[string]nativeTrack{}
	a.remotePages = map[string][]string{}
	a.remoteURL = map[string]cachedNeteaseStream{}
	a.remoteLyrics = map[string][]nativeLyric{}
	a.searchRows = nil
	a.notice = "已退出网易云音乐登录"
	a.refresh()
}

func qrPNG(raw string) ([]byte, error) {
	code, err := qr.Encode(raw, qr.M)
	if err != nil {
		return nil, err
	}
	const margin = 4
	modules := code.Size + margin*2
	scale := 512 / modules
	if scale < 10 {
		scale = 10
	}
	size := modules * scale
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetRGBA(x, y, white)
		}
	}
	for my := 0; my < code.Size; my++ {
		for mx := 0; mx < code.Size; mx++ {
			if !code.Black(mx, my) {
				continue
			}
			x0 := (mx + margin) * scale
			y0 := (my + margin) * scale
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetRGBA(x0+dx, y0+dy, black)
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (a *nativeApp) saveAuthQR() {
	if a.authURL == "" || time.Now().After(a.authExpires) {
		a.fail("二维码已过期，请重新获取")
		return
	}
	data, err := qrPNG(a.authURL)
	if err != nil {
		a.fail("生成二维码图片失败")
		return
	}
	if runtime.GOOS == "android" || runtime.GOOS == "ios" {
		a.cx.SavePhoto(core.PhotoSaveOptions{
			Name: "interlude-netease-qr.png",
			MIME: "image/png",
			Data: data,
		}, func(saved bool, _ string, err error) {
			if err != nil {
				a.fail("保存二维码到相册失败：" + err.Error())
				return
			}
			if saved {
				a.notice = "二维码已保存到相册，请在网易云音乐扫一扫中选图确认"
				a.refresh()
			}
		})
		return
	}
	a.cx.SaveFile(core.SaveOptions{
		Name: "interlude-netease-qr.png",
		MIME: "image/png",
		Data: data,
	}, func(saved bool, _ string, err error) {
		if err != nil {
			a.fail("保存二维码失败：" + err.Error())
			return
		}
		if saved {
			a.notice = "二维码已保存，请用网易云音乐扫码确认"
			a.refresh()
		}
	})
}

func formatPlayCount(n int64) string {
	switch {
	case n <= 0:
		return ""
	case n >= 100000000:
		return fmt.Sprintf("%.1f亿", float64(n)/100000000)
	case n >= 10000:
		return fmt.Sprintf("%d万", n/10000)
	default:
		return strconv.FormatInt(n, 10)
	}
}

func (a *nativeApp) fetchNeteaseAccount(kind, arg string) {
	if kind == "" || a.ncm == nil {
		return
	}
	sess := a.currentSession()
	requiresAuth := kind == "netease-my" || kind == "netease-daily"
	if requiresAuth && (!sess.Valid() || a.authStatus != "connected") {
		a.fail("请先登录网易云音乐")
		return
	}
	reqKey, snap, ok := a.account.BeginRequest(kind, arg)
	if !ok {
		return
	}
	a.problem = ""
	a.refresh()
	loggedIn := sess.Valid() && a.authStatus == "connected"
	go func() {
		var (
			playlists []netease.Playlist
			tracks    []netease.Track
			detail    netease.PlaylistDetail
			err       error
		)
		switch kind {
		case "netease-my":
			playlists, err = a.ncm.UserPlaylists(snap.Ctx, sess, sess.UserID, 100, 0)
		case "netease-recommend":
			playlists, err = a.ncm.RecommendPlaylists(snap.Ctx, sess)
		case "netease-daily":
			tracks, err = a.ncm.DailySongs(snap.Ctx, sess)
		case "netease-playlist":
			detail, err = a.ncm.PlaylistTracks(snap.Ctx, sess, arg)
			tracks = detail.Tracks
		default:
			err = errors.New("不支持的网易云请求")
		}
		a.cx.Post(func() {
			if !a.account.Matches(snap) {
				return
			}
			a.account.EndRequest(snap, reqKey)
			if err != nil {
				a.fail(friendlyError(err, "读取网易云数据失败，请检查网络后重试"))
				return
			}
			ids := make([]string, 0, len(playlists)+len(tracks))
			for _, p := range playlists {
				if p.ID == "" {
					continue
				}
				id := "r:" + p.ID
				existing := a.remoteMix[id]
				existing.ID = id
				existing.Name = p.Name
				existing.Note = p.Subtitle
				existing.SpecialType = p.SpecialType
				if p.SpecialType == 5 {
					a.heartPlaylistID = p.ID
				}
				if p.CoverURL != "" {
					existing.Cover = p.CoverURL
				}
				if badge := formatPlayCount(p.PlayCount); badge != "" {
					existing.Badge = badge
				}
				a.remoteMix[id] = existing
				ids = append(ids, id)
			}
			for _, t := range tracks {
				v := a.addDirectNetEaseTrack(t)
				ids = append(ids, v.ID)
			}
			switch kind {
			case "netease-my":
				a.remotePages["cloud"] = ids
				a.accountCache["cloud"] = time.Now()
			case "netease-recommend":
				a.remotePages["recommend"] = ids
				a.accountCache["recommend"] = time.Now()
			case "netease-daily":
				a.remotePages["daily"] = ids
				a.accountCache["daily"] = time.Now()
			case "netease-playlist":
				m := a.remoteMix["r:"+arg]
				m.ID = "r:" + arg
				if detail.Name != "" {
					m.Name = detail.Name
				}
				if detail.CoverURL != "" {
					m.Cover = detail.CoverURL
				}
				m.TrackCount = detail.TrackCount
				m.TrackIDs = detail.TrackIDs
				m.PageErr = ""
				if detail.Truncated {
					if !loggedIn {
						m.Note = "未登录仅展示部分曲目，登录网易云可查看完整歌单"
					} else {
						m.Note = fmt.Sprintf("共 %d 首 · 已加载 %d 首", detail.TrackCount, len(ids))
					}
				}
				m.Songs = ids
				a.remoteMix[m.ID] = m
				a.touchRemoteMix(m.ID)
				if a.playCtxListID == m.ID && len(a.playCtxIDs) > 0 {
					if a.current == "" || slices.Contains(m.Songs, a.current) {
						a.playCtxIDs = append([]string(nil), m.Songs...)
					}
					if len(m.TrackIDs) > len(m.Songs) && a.current != "" {
						a.maybePrefetchPlaylistForPlayback(a.current)
					}
				}
				a.pruneRemoteCaches()
			}
			a.refresh()
		})
	}()
}

const playlistMoreBatchSize = 200

func (a *nativeApp) fetchNeteasePlaylistMore(arg string) {
	arg = strings.TrimPrefix(strings.TrimSpace(arg), "r:")
	if arg == "" || a.ncm == nil {
		return
	}
	m, ok := a.remoteMix["r:"+arg]
	if !ok || len(m.TrackIDs) == 0 {
		return
	}
	have := make(map[string]struct{}, len(m.Songs))
	for _, id := range m.Songs {
		have[id] = struct{}{}
	}
	nextIDs := make([]int64, 0, playlistMoreBatchSize)
	for _, rawID := range m.TrackIDs {
		if rawID <= 0 {
			continue
		}
		fullID := "r:netease:" + strconv.FormatInt(rawID, 10)
		if _, exists := have[fullID]; exists {
			continue
		}
		nextIDs = append(nextIDs, rawID)
		if len(nextIDs) >= playlistMoreBatchSize {
			break
		}
	}
	if len(nextIDs) == 0 {
		return
	}
	reqKey, snap, started := a.account.BeginRequest("netease-playlist-more", arg)
	if !started {
		return
	}
	sess := a.currentSession()
	m.PageErr = ""
	a.remoteMix[m.ID] = m
	a.refresh()

	go func() {
		extra, err := a.ncm.SongDetails(snap.Ctx, sess, nextIDs)
		a.cx.Post(func() {
			if !a.account.Matches(snap) {
				return
			}
			a.account.EndRequest(snap, reqKey)
			cur, exists := a.remoteMix["r:"+arg]
			if !exists {
				a.refresh()
				return
			}
			if err != nil {
				cur.PageErr = friendlyError(err, "加载更多曲目失败，请点按重试")
				a.remoteMix[cur.ID] = cur
				a.refresh()
				return
			}
			byID := make(map[string]netease.Track, len(extra))
			for _, t := range extra {
				if t.ID != "" {
					byID[t.ID] = t
				}
			}
			seen := make(map[string]struct{}, len(cur.Songs))
			for _, id := range cur.Songs {
				seen[id] = struct{}{}
			}
			added := 0
			for _, rawID := range nextIDs {
				key := strconv.FormatInt(rawID, 10)
				t, ok := byID[key]
				if !ok {
					continue
				}
				v := a.addDirectNetEaseTrack(t)
				if _, dup := seen[v.ID]; dup {
					continue
				}
				seen[v.ID] = struct{}{}
				cur.Songs = append(cur.Songs, v.ID)
				added++
			}
			if added == 0 {
				// Trim unresolvable tail IDs so the user is not stuck in an endless load-more loop.
				cur.TrackIDs = nil
			}
			cur.PageErr = ""
			total := max(cur.TrackCount, len(cur.TrackIDs), len(cur.Songs))
			if len(cur.TrackIDs) > len(cur.Songs) {
				cur.Note = fmt.Sprintf("共 %d 首 · 已加载 %d 首", total, len(cur.Songs))
			} else if total > 0 {
				cur.Note = fmt.Sprintf("共 %d 首", len(cur.Songs))
			}
			a.remoteMix[cur.ID] = cur
			a.touchRemoteMix(cur.ID)
			if (a.playCtxListID == cur.ID || (a.playCtxListID == "" && a.playCtxTitle == cur.Name)) && len(a.playCtxIDs) > 0 {
				a.playCtxIDs = append([]string(nil), cur.Songs...)
			}
			a.pruneRemoteCaches()
			a.refresh()
		})
	}()
}

func (a *nativeApp) addDirectNetEaseTrack(t netease.Track) nativeTrack {
	id := "r:netease:" + t.ID
	note := "网易云音乐"
	if strings.TrimSpace(t.Album) != "" {
		note = "网易云 · " + strings.TrimSpace(t.Album)
	}
	v := nativeTrack{
		ID:       id,
		Title:    t.Title,
		Artist:   t.Artist,
		Source:   "netease",
		Cover:    t.CoverURL,
		Note:     note,
		Seconds:  t.Duration,
		Playable: !t.Unavailable,
		VIP:      t.VIP,
	}
	a.remoteTrack[id] = v
	return v
}

func neteaseRawSongID(id string) (string, bool) {
	if raw, ok := strings.CutPrefix(strings.TrimSpace(id), "r:netease:"); ok && raw != "" {
		return raw, true
	}
	return "", false
}

func (a *nativeApp) startHeartbeat(playlistArg string) {
	if a.ncm == nil {
		return
	}
	if !a.currentSession().Valid() || a.authStatus != "connected" {
		a.openSheet("login")
		a.notice = "登录网易云音乐后即可开启心动模式"
		a.refresh()
		return
	}
	if a.heartBusy {
		return
	}

	pid := strings.TrimPrefix(strings.TrimSpace(playlistArg), "r:")
	if pid == "" {
		pid = a.heartPlaylistID
	}
	if pid == "" {
		for _, m := range a.remoteMix {
			if m.SpecialType == 5 && strings.HasPrefix(m.ID, "r:") {
				pid = strings.TrimPrefix(m.ID, "r:")
				break
			}
		}
	}

	var seedID string
	if raw, ok := neteaseRawSongID(a.current); ok {
		seedID = raw
	}
	if seedID == "" && pid != "" {
		if m, ok := a.remoteMix["r:"+pid]; ok && len(m.Songs) > 0 {
			cands := make([]string, 0, len(m.Songs))
			for _, id := range m.Songs {
				if raw, ok := neteaseRawSongID(id); ok && a.canPlay(id) {
					cands = append(cands, raw)
				}
			}
			if len(cands) > 0 {
				seedID = cands[rand.IntN(len(cands))]
			}
		}
	}
	if seedID == "" {
		cands := make([]string, 0, len(a.prefs.Likes))
		for _, id := range a.likeIDs() {
			if raw, ok := neteaseRawSongID(id); ok && a.canPlay(id) {
				cands = append(cands, raw)
			}
		}
		if len(cands) > 0 {
			seedID = cands[rand.IntN(len(cands))]
		}
	}

	a.heartEpoch++
	epoch := a.heartEpoch
	a.heartBusy = true
	a.problem = ""
	a.notice = "正在开启心动模式…"
	a.refresh()

	snap, sess := a.accountSnapshot()
	go func() {
		resolvedPID := pid
		resolvedSeed := seedID
		var seedTrack *netease.Track

		if resolvedPID == "" {
			lists, err := a.ncm.UserPlaylists(snap.Ctx, sess, sess.UserID, 100, 0)
			if err != nil {
				a.cx.Post(func() {
					if epoch != a.heartEpoch || !a.account.Matches(snap) {
						return
					}
					a.heartBusy = false
					a.notice = ""
					a.fail(friendlyError(err, "无法读取网易云红心歌单，请稍后重试"))
				})
				return
			}
			for _, p := range lists {
				if p.SpecialType == 5 && p.ID != "" {
					resolvedPID = p.ID
					break
				}
			}
			if resolvedPID == "" {
				for _, p := range lists {
					if !p.Subscribed && p.ID != "" {
						resolvedPID = p.ID
						break
					}
				}
			}
		}
		if resolvedPID == "" {
			a.cx.Post(func() {
				if epoch != a.heartEpoch || !a.account.Matches(snap) {
					return
				}
				a.heartBusy = false
				a.notice = ""
				a.fail("未找到网易云「我喜欢的音乐」歌单")
			})
			return
		}

		if resolvedSeed == "" {
			detail, err := a.ncm.PlaylistTracks(snap.Ctx, sess, resolvedPID)
			if err != nil {
				a.cx.Post(func() {
					if epoch != a.heartEpoch || !a.account.Matches(snap) {
						return
					}
					a.heartBusy = false
					a.notice = ""
					a.fail(friendlyError(err, "无法读取红心歌单曲目，请稍后重试"))
				})
				return
			}
			cands := make([]netease.Track, 0, len(detail.Tracks))
			for _, tr := range detail.Tracks {
				if !tr.Unavailable && tr.ID != "" {
					cands = append(cands, tr)
				}
			}
			if len(cands) == 0 && len(detail.Tracks) > 0 {
				cands = detail.Tracks
			}
			if len(cands) == 0 {
				a.cx.Post(func() {
					if epoch != a.heartEpoch || !a.account.Matches(snap) {
						return
					}
					a.heartBusy = false
					a.notice = ""
					a.fail("网易云「我喜欢的音乐」里还没有歌曲")
				})
				return
			}
			pick := cands[rand.IntN(len(cands))]
			resolvedSeed = pick.ID
			seedTrack = &pick
		}

		items, err := a.ncm.IntelligenceList(snap.Ctx, sess, resolvedSeed, resolvedPID, resolvedSeed, 1)
		a.cx.Post(func() {
			if epoch != a.heartEpoch || !a.account.Matches(snap) {
				return
			}
			a.heartBusy = false
			a.notice = ""
			if err != nil {
				a.fail(friendlyError(err, "暂时无法开启心动模式，请稍后重试"))
				return
			}
			a.heartPlaylistID = resolvedPID
			if seedTrack != nil {
				a.addDirectNetEaseTrack(*seedTrack)
			}
			seen := make(map[string]struct{}, len(items)+1)
			ids := make([]string, 0, len(items)+1)
			seedFullID := "r:netease:" + resolvedSeed
			if _, ok := a.rawTrack(seedFullID); ok {
				seen[seedFullID] = struct{}{}
				ids = append(ids, seedFullID)
			}
			recCount := 0
			for _, item := range items {
				v := a.addDirectNetEaseTrack(item.Track)
				if item.Recommended {
					recCount++
					if v.Note != "" {
						v.Note = "心动推荐 · " + v.Note
					} else {
						v.Note = "心动推荐"
					}
					a.remoteTrack[v.ID] = v
				}
				if _, dup := seen[v.ID]; dup {
					continue
				}
				seen[v.ID] = struct{}{}
				ids = append(ids, v.ID)
			}
			if len(ids) == 0 {
				a.fail("心动模式暂未返回可播放曲目")
				return
			}
			a.settleMessage()
			if !a.isHeartbeatQueue() {
				a.heartPrevTitle = a.playCtxTitle
				a.heartPrevIDs = append([]string(nil), a.playCtxIDs...)
			}
			a.setPlayContext("心动模式", ids)
			msg := fmt.Sprintf("已开启心动模式 · %d 首", len(ids))
			if recCount > 0 {
				msg = fmt.Sprintf("已开启心动模式 · %d 首（含 %d 首新推荐）", len(ids), recCount)
			}
			if a.current == seedFullID && a.p.playing {
				a.inform(msg, nil, nil)
				return
			}
			for _, id := range ids {
				if a.canPlay(id) {
					a.selected = id
					a.playRemoteTrack(id, true, 0)
					a.inform(msg, nil, nil)
					return
				}
			}
			a.fail("心动模式返回的曲目均暂无版权")
		})
	}()
}

func (a *nativeApp) stopHeartbeat() {
	a.heartEpoch++
	a.heartBusy = false
	if !a.isHeartbeatQueue() {
		a.refresh()
		return
	}
	prevTitle := a.heartPrevTitle
	prevIDs := a.heartPrevIDs
	a.heartPrevTitle = ""
	a.heartPrevIDs = nil
	if len(prevIDs) > 0 && prevTitle != "心动模式" {
		a.setPlayContext(prevTitle, prevIDs)
	} else {
		a.clearPlayContext()
	}
	a.inform("已退出心动模式", nil, nil)
	a.refresh()
}

func (a *nativeApp) scheduleCacheRemoteTrack(id, rawURL, ext string, headers map[string]string) {
	if a.cache == nil || id == "" || rawURL == "" {
		return
	}
	snap, _ := a.accountSnapshot()
	if len(headers) == 0 {
		a.cacheRemoteTrackWithSnapshot(snap, id, rawURL, ext, headers)
		return
	}
	if a.cacheTimers == nil {
		a.cacheTimers = map[string]*time.Timer{}
	}
	if old := a.cacheTimers[id]; old != nil {
		old.Stop()
	}
	// Delay background caching briefly for header-authenticated streams (e.g. Bilibili CDN)
	// so the downloader does not contend with the player's initial connection.
	var timer *time.Timer
	timer = time.AfterFunc(2500*time.Millisecond, func() {
		a.cx.Post(func() {
			if cur, ok := a.cacheTimers[id]; ok && cur == timer {
				delete(a.cacheTimers, id)
			}
			if !a.account.Matches(snap) || a.cache == nil || a.cache.Has(id) {
				return
			}
			if a.current != id && a.nextQueueTrackID() != id {
				return
			}
			a.cacheRemoteTrackWithSnapshot(snap, id, rawURL, ext, headers)
		})
	})
	a.cacheTimers[id] = timer
}

func (a *nativeApp) cacheRemoteTrack(id, rawURL, ext string, headers map[string]string) {
	snap, _ := a.accountSnapshot()
	a.cacheRemoteTrackWithSnapshot(snap, id, rawURL, ext, headers)
}

func (a *nativeApp) cacheRemoteTrackWithSnapshot(snap accountSessionSnapshot, id, rawURL, ext string, headers map[string]string) {
	if a.cache == nil || id == "" || rawURL == "" {
		return
	}
	if a.cacheTasks == nil {
		a.cacheTasks = map[string]activeCacheTask{}
	}
	if _, busy := a.cacheTasks[id]; busy {
		return
	}
	if a.cacheSem == nil {
		a.cacheSem = make(chan struct{}, maxConcurrentCacheDownloads)
	}
	dlCtx, cancel := context.WithCancel(snap.Ctx)
	a.cacheTaskSeq++
	seq := a.cacheTaskSeq
	a.cacheTasks[id] = activeCacheTask{cancel: cancel, seq: seq}
	sem := a.cacheSem
	keep := a.current
	go func() {
		defer cancel()
		defer a.cx.Post(func() {
			if cur, ok := a.cacheTasks[id]; ok && cur.seq == seq {
				delete(a.cacheTasks, id)
			}
		})
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
		case <-dlCtx.Done():
			return
		}
		p, err := a.cache.DownloadWithHeaders(dlCtx, nil, id, rawURL, ext, keep, headers)
		if err != nil || p == "" {
			return
		}
		a.cx.Post(func() {
			if !a.account.Matches(snap) || dlCtx.Err() != nil {
				return
			}
			// If the active track is still stuck buffering or errored out on the remote stream,
			// seamlessly switch to the newly cached local file.
			if a.current == id && (a.p.buffering || a.playErr != "") {
				if src := a.sourceFor(id); src != "" {
					a.assign(id, src, true, false)
				}
			}
			a.refresh()
		})
	}()
}
