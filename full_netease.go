package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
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
	headers map[string]string
	trial   bool
	expires time.Time
}

func (a *nativeApp) loadNeteaseSession() {
	if runtime.GOOS != "android" {
		if a.ncmPath != "" {
			if raw, err := os.ReadFile(a.ncmPath); err == nil {
				var s netease.Session
				if json.Unmarshal(raw, &s) == nil && s.Valid() {
					a.ncmSession = s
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
			if a.accountEpoch == 0 && !a.ncmSession.Valid() {
				a.ncmSession = s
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
	if a.authBusy || !a.ncmSession.Valid() || a.ncm == nil {
		return
	}
	a.authBusy = true
	a.problem = ""
	a.refresh()
	sess, epoch := a.ncmSession, a.accountEpoch
	go func() {
		acc, err := a.ncm.Account(a.ctx, sess)
		a.cx.Post(func() {
			if epoch != a.accountEpoch {
				return
			}
			a.authBusy = false
			if err != nil {
				a.ncmSession = netease.Session{}
				_ = a.persistNeteaseSession(netease.Session{})
				a.authStatus = "signed-out"
				a.handle = ""
				a.fail(err.Error())
				return
			}
			sess.UserID = acc.UserID
			sess.Nickname = acc.Nickname
			sess.VIPType = acc.VIPType
			a.ncmSession = sess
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
				a.fail(err.Error())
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
					a.fail(err.Error())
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
				a.ncmSession = sess
				a.authStatus = "connected"
				a.handle = acc.Nickname
				a.authKey = ""
				a.authURL = ""
				a.qr = ""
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
	a.ncmSession = netease.Session{}
	a.accountEpoch++
	a.searchEpoch++
	a.playEpoch++
	a.authBusy = false
	a.pollBusy = false
	a.searchBusy = false
	a.authStatus = "signed-out"
	a.authKey = ""
	a.authURL = ""
	a.qr = ""
	a.handle = ""
	a.clearPlayContext()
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
	if kind == "" || a.authBusy || a.ncm == nil {
		return
	}
	requiresAuth := kind == "netease-my" || kind == "netease-daily"
	if requiresAuth && (!a.ncmSession.Valid() || a.authStatus != "connected") {
		a.fail("请先登录网易云音乐")
		return
	}
	a.authBusy = true
	a.problem = ""
	a.refresh()
	sess, epoch := a.ncmSession, a.accountEpoch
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
			playlists, err = a.ncm.UserPlaylists(a.ctx, sess, sess.UserID, 100, 0)
		case "netease-recommend":
			playlists, err = a.ncm.RecommendPlaylists(a.ctx, sess)
		case "netease-daily":
			tracks, err = a.ncm.DailySongs(a.ctx, sess)
		case "netease-playlist":
			detail, err = a.ncm.PlaylistTracks(a.ctx, sess, arg)
			tracks = detail.Tracks
		default:
			err = errors.New("不支持的网易云请求")
		}
		a.cx.Post(func() {
			if epoch != a.accountEpoch {
				return
			}
			a.authBusy = false
			if err != nil {
				a.fail(err.Error())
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
			case "netease-recommend":
				a.remotePages["recommend"] = ids
			case "netease-daily":
				a.remotePages["daily"] = ids
			case "netease-playlist":
				m := a.remoteMix["r:"+arg]
				m.ID = "r:" + arg
				if detail.Name != "" {
					m.Name = detail.Name
				}
				if detail.CoverURL != "" {
					m.Cover = detail.CoverURL
				}
				if detail.Truncated {
					if !loggedIn {
						m.Note = "未登录仅展示部分曲目，登录网易云可查看完整歌单"
					} else {
						m.Note = fmt.Sprintf("共 %d 首 · 已加载前 %d 首", detail.TrackCount, len(ids))
					}
				}
				m.Songs = ids
				a.remoteMix[m.ID] = m
			}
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
		Note:     note,
		Seconds:  t.Duration,
		Playable: !t.Unavailable,
		VIP:      t.VIP,
	}
	a.remoteTrack[id] = v
	return v
}

func (a *nativeApp) playNeteaseTrack(id string, openPlayer bool, advanceDir int) {
	songID, ok := strings.CutPrefix(id, "r:netease:")
	if !ok || songID == "" || a.ncm == nil {
		return
	}
	// Prefer local disk LRU cache first: zero network requests for cached tracks.
	if a.cache != nil {
		if _, cached := a.cache.Path(id); cached {
			if a.assign(id, "netease", true, true) {
				a.ensureNeteaseLyrics(id)
				if openPlayer {
					a.navTo("player")
				}
				a.updatePlayer("")
				a.refresh()
				return
			}
		}
	}
	if st, cached := a.remoteURL[id]; cached && st.url != "" && time.Now().Before(st.expires) {
		if a.assign(id, "netease", true, true) {
			a.ensureNeteaseLyrics(id)
			if !st.trial {
				a.cacheNeteaseTrack(id, st.url, st.ext)
			} else {
				a.notice = "当前为 VIP 试听片段"
			}
			if openPlayer {
				a.navTo("player")
			}
			a.updatePlayer("")
			a.refresh()
			return
		}
	}
	a.playEpoch++
	epoch := a.playEpoch
	sess := a.ncmSession
	a.problem = ""
	a.notice = "正在获取网易云音源…"
	a.refresh()
	go func() {
		st, err := a.ncm.SongURL(a.ctx, sess, songID, "exhigh")
		a.cx.Post(func() {
			if epoch != a.playEpoch {
				return
			}
			a.notice = ""
			if err != nil || st.URL == "" {
				msg := "暂时无法获取该曲目的播放地址"
				if t, exists := a.track(id); exists && t.VIP {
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
			a.remoteURL[id] = cachedNeteaseStream{
				url:     st.URL,
				ext:     st.Type,
				trial:   st.Trial,
				expires: time.Now().Add(15 * time.Minute),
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
			if !a.assign(id, "netease", true, true) {
				a.fail("无法开始播放这首网易云曲目")
				return
			}
			a.ensureNeteaseLyrics(id)
			if !st.Trial {
				a.cacheNeteaseTrack(id, st.URL, st.Type)
			} else {
				a.notice = "当前为 VIP 试听片段"
			}
			if openPlayer {
				a.navTo("player")
			}
			a.updatePlayer("")
			a.refresh()
		})
	}()
}

func (a *nativeApp) cacheNeteaseTrack(id, rawURL, ext string) {
	a.cacheRemoteTrack(id, rawURL, ext, nil)
}

func (a *nativeApp) cacheRemoteTrack(id, rawURL, ext string, headers map[string]string) {
	if a.cache == nil || id == "" || rawURL == "" {
		return
	}
	keep := a.current
	go func() {
		if _, err := a.cache.DownloadWithHeaders(a.ctx, nil, id, rawURL, ext, keep, headers); err != nil {
			return
		}
		a.cx.Post(func() {
			if a.route == "settings" {
				a.refresh()
			}
		})
	}()
}

func (a *nativeApp) ensureNeteaseLyrics(id string) {
	songID, ok := strings.CutPrefix(id, "r:netease:")
	if !ok || songID == "" || a.ncm == nil {
		return
	}
	if _, exists := a.remoteLyrics[id]; exists {
		return
	}
	sess := a.ncmSession
	go func() {
		lines, err := a.ncm.SongTimedLyrics(a.ctx, sess, songID)
		if err != nil {
			return
		}
		out := make([]nativeLyric, 0, len(lines))
		for _, l := range lines {
			out = append(out, nativeLyric{Time: l.TimeSec, Text: l.Text})
		}
		a.cx.Post(func() {
			a.remoteLyrics[id] = out
			if a.current == id {
				a.updatePlayer("")
			}
		})
	}()
}

func (a *nativeApp) searchNeteaseDirect(q, filter string, epoch uint64) {
	a.searchBusy = true
	a.refresh()
	sess, account := a.ncmSession, a.accountEpoch
	go func() {
		tracks, err := a.ncm.SearchSongs(a.ctx, sess, q, 25)
		a.cx.Post(func() {
			if epoch != a.searchEpoch || account != a.accountEpoch || a.filter != filter || a.query != q {
				return
			}
			a.searchBusy = false
			if err != nil {
				a.problem = err.Error()
			} else {
				for _, t := range tracks {
					item := a.addDirectNetEaseTrack(t)
					if !slices.ContainsFunc(a.searchRows, func(e nativeTrack) bool { return e.ID == item.ID }) {
						a.searchRows = append(a.searchRows, item)
					}
				}
			}
			if len(a.searchRows) == 0 && a.problem == "" && a.route == "result" {
				a.route = "empty"
			}
			a.refresh()
		})
	}()
}
