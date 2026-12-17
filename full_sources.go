package main

import (
	"encoding/json"
	"errors"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/shenjing023/interlude/internal/demoflow"
	"github.com/shenjing023/interlude/internal/sources"
	"rsc.io/qr"
)

const nativeConnectionKey = "provider-connection-v1"

func (a *nativeApp) loadDevice() {
	if runtime.GOOS != "android" {
		a.device = sources.LoadDevice(a.connPath)
		a.resumeAuth()
		return
	}
	a.secretStore = a.cx.Secrets()
	go func() {
		raw, ok, err := a.secretStore.Get(nativeConnectionKey)
		var d sources.Device
		if err != nil || !ok || json.Unmarshal([]byte(raw), &d) != nil || !d.Valid() {
			return
		}
		a.cx.Post(func() {
			if a.accountEpoch == 0 {
				a.device = d
				a.resumeAuth()
				a.refresh()
			}
		})
	}()
}
func (a *nativeApp) persistDevice(d sources.Device) error {
	if runtime.GOOS != "android" {
		return sources.SaveDevice(a.connPath, d)
	}
	if d.URL == "" {
		return a.secretStore.Delete(nativeConnectionKey)
	}
	b, e := json.Marshal(d)
	if e != nil {
		return e
	}
	return a.secretStore.Set(nativeConnectionKey, string(b))
}
func (a *nativeApp) setConnection(url, code string, clear bool) {
	var d sources.Device
	if !clear {
		u, err := sources.ValidateDeviceURL(url)
		if err != nil {
			a.fail(err.Error())
			return
		}
		d = sources.Device{URL: u, Code: strings.TrimSpace(code)}
		if !d.Valid() {
			a.fail("请填写部署间奏服务时设置的接入码")
			return
		}
	}
	if err := a.persistDevice(d); err != nil {
		a.fail("无法保存设备连接")
		return
	}
	old := a.device
	a.device = d
	a.accountEpoch++
	a.resetSearch()
	a.authBusy = false
	a.authStatus = "signed-out"
	a.authURL = ""
	a.qr = ""
	a.handle = ""
	a.remoteMix = map[string]nativeCollection{}
	a.remoteTrack = map[string]nativeTrack{}
	a.remotePages = map[string][]string{}
	if old.Valid() && old.Session != "" {
		go func() { _, _ = old.Call(a.ctx, sources.Call{Action: "auth-logout"}) }()
	}
	if !clear {
		a.prefs.Demo = false
		a.save()
		a.notice = "已保存服务连接"
	} else {
		a.notice = "已移除服务连接"
	}
	a.problem = ""
	a.refresh()
}
func (a *nativeApp) resumeAuth() {
	if a.device.Valid() && a.device.Session != "" && !a.prefs.Demo {
		a.realAuth("auth-status")
	}
}
func (a *nativeApp) authorization(kind string) {
	if a.prefs.Demo {
		switch kind {
		case "auth-start":
			a.demoAuth = "demo-waiting"
			a.demoExpires = time.Now().Add(60 * time.Second)
		case "auth-scan":
			if a.demoAuth != "demo-waiting" {
				return
			}
			if time.Now().After(a.demoExpires) {
				a.demoAuth = "demo-expired"
			} else {
				a.demoAuth = "demo-scanned"
			}
		case "auth-approve":
			if a.demoAuth != "demo-scanned" {
				return
			}
			if time.Now().After(a.demoExpires) {
				a.demoAuth = "demo-expired"
			} else {
				a.prefs.DemoSigned = true
				if a.save() {
					a.demoAuth = "demo-connected"
				} else {
					a.prefs.DemoSigned = false
				}
			}
		case "auth-cancel":
			a.demoAuth = "demo-cancelled"
		case "auth-logout":
			a.prefs.DemoSigned = false
			if a.save() {
				a.demoAuth = "signed-out"
			} else {
				a.prefs.DemoSigned = true
			}
		}
		a.refresh()
		return
	}
	switch kind {
	case "auth-start", "auth-status", "auth-logout":
		a.realAuth(kind)
	case "auth-cancel":
		a.realAuth("auth-logout")
	case "auth-open":
		if a.authURL == "" || time.Now().After(a.authExpires) || !sources.ValidAuthURL(a.authURL) {
			a.fail("二维码已过期，请重新获取")
			return
		}
		a.openWebsite(a.authURL)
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
func (a *nativeApp) realAuth(kind string) {
	if a.authBusy {
		return
	}
	if !a.device.Valid() {
		a.fail("请先在设置中连接已获批的间奏服务")
		return
	}
	if kind == "auth-status" && time.Now().Before(a.retryAt) {
		a.notice = "请稍等几秒再检查"
		a.refresh()
		return
	}
	a.authBusy = true
	a.problem = ""
	a.refresh()
	d, epoch := a.device, a.accountEpoch
	go func() {
		r, err := d.Call(a.ctx, sources.Call{Action: kind})
		a.cx.Post(func() {
			if epoch != a.accountEpoch {
				return
			}
			a.authBusy = false
			if err != nil {
				a.fail(err.Error())
				return
			}
			if kind == "auth-logout" && r.OK {
				d.Session = ""
				if err := a.persistDevice(d); err != nil {
					a.fail("无法清除设备授权")
					return
				}
				a.device = d
				a.accountEpoch++
				a.searchEpoch++
				a.searchBusy = false
				a.authStatus = "signed-out"
				a.authURL = ""
				a.qr = ""
				a.handle = ""
				a.remoteMix = map[string]nativeCollection{}
				a.remoteTrack = map[string]nativeTrack{}
				a.remotePages = map[string][]string{}
				a.searchRows = nil
				a.searchNext = ""
				a.refresh()
				return
			}
			if r.AuthStatus != "" {
				a.authStatus = r.AuthStatus
			}
			if !r.OK {
				a.fail(r.Error)
				return
			}
			if kind == "auth-start" && r.Session != "" {
				d.Session = r.Session
				if err := a.persistDevice(d); err != nil {
					a.fail("无法安全保存授权会话")
					return
				}
				a.device = d
			}
			a.handle = r.Handle
			a.retryAt = time.Unix(r.RetryAt, 0)
			a.authExpires = time.Unix(r.ExpiresAt, 0)
			if r.AuthStatus == "waiting" && sources.ValidAuthURL(r.AuthURL) {
				a.authURL = r.AuthURL
				a.qr = authQR(r.AuthURL)
			} else if r.AuthStatus != "waiting" {
				a.authURL = ""
				a.qr = ""
			}
			a.refresh()
			if a.route == "login" && a.authStatus == "waiting" {
				delay := max(4*time.Second, time.Until(a.retryAt))
				if delay < 30*time.Second && time.Now().Add(delay).Before(a.authExpires) {
					time.AfterFunc(delay, func() {
						a.cx.Post(func() {
							if a.accountEpoch == epoch && a.route == "login" && a.authStatus == "waiting" && !a.prefs.Demo {
								a.realAuth("auth-status")
							}
						})
					})
				}
			}
		})
	}()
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
	if !a.prefs.Demo && a.device.Valid() && a.authStatus == "connected" {
		a.fetchAccount(accountAction(route), "")
	}
}
func (a *nativeApp) fetchAccount(kind, arg string) {
	if kind == "" || a.authBusy {
		return
	}
	if !a.device.Valid() || a.authStatus != "connected" {
		a.fail("请先完成网易云授权")
		return
	}
	a.authBusy = true
	a.refresh()
	d, epoch := a.device, a.accountEpoch
	go func() {
		r, e := d.Call(a.ctx, sources.Call{Action: kind, ID: arg})
		a.cx.Post(func() {
			if epoch != a.accountEpoch {
				return
			}
			a.authBusy = false
			if e != nil {
				a.fail(e.Error())
				return
			}
			if !r.OK {
				if r.AuthStatus != "" {
					a.authStatus = r.AuthStatus
				}
				a.fail(r.Error)
				return
			}
			ids := []string{}
			for _, p := range r.Playlists {
				id := "r:" + p.ID
				if p.ID == "" {
					continue
				}
				if _, ok := a.remoteMix[id]; !ok {
					a.remoteMix[id] = nativeCollection{ID: id, Name: p.Name, Note: p.Subtitle}
				}
				ids = append(ids, id)
			}
			for _, t := range r.Tracks {
				v := a.addNetEase(t)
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
				m.Songs = ids
				a.remoteMix[m.ID] = m
			}
			a.refresh()
		})
	}()
}
func (a *nativeApp) addNetEase(t sources.Track) nativeTrack {
	id := "r:netease:" + t.ID
	v := nativeTrack{ID: id, Title: t.Title, Artist: t.Artist, Source: "netease", Note: "网易云 · 正式曲目信息", Seconds: t.Duration}
	a.remoteTrack[id] = v
	return v
}
func (a *nativeApp) addYouTube(t sources.Video) nativeTrack {
	id := "r:youtube:" + t.ID
	v := nativeTrack{ID: id, Title: t.Title, Artist: t.Channel, Source: "youtube", Note: "YouTube · 正式视频结果（非音频）"}
	a.remoteTrack[id] = v
	return v
}
func (a *nativeApp) resetSearch() {
	a.searchEpoch++
	a.searchBusy = false
	a.searchRows = nil
	a.searchNext = ""
	a.filter = "all"
}
func (a *nativeApp) search(raw, filter string, appendPage bool) {
	q, e := sources.Query(raw)
	if e != nil {
		a.fail(e.Error())
		return
	}
	if !slices.Contains([]string{"all", "local", "netease", "youtube", "bilibili"}, filter) {
		filter = "all"
	}
	a.searchEpoch++
	epoch := a.searchEpoch
	page := ""
	if appendPage && a.query == q && a.filter == filter {
		page = a.searchNext
	} else {
		appendPage = false
		a.searchRows = nil
		a.searchNext = ""
	}
	a.query, a.filter = q, filter
	a.searchBusy = false
	a.problem = ""
	a.notice = ""
	if a.route == "search" {
		a.navTo("result")
	} else {
		a.route = "result"
	}
	needle := strings.ToLower(q)
	if (filter == "all" || filter == "local") && !appendPage {
		for _, item := range a.local.Songs {
			if id := "l:" + item.ID; id != a.hidden && strings.Contains(strings.ToLower(item.Title), needle) {
				a.searchRows = append(a.searchRows, a.displayTrack(a.localTrack(item)))
			}
		}
	}
	if filter == "local" {
		if a.local.ReadOnly() {
			a.fail("曲库索引无法读取，原音频仍保留")
			return
		}
		if len(a.searchRows) == 0 {
			a.route = "empty"
		}
		a.refresh()
		return
	}
	if filter != "all" && !a.allowed(filter) {
		a.fail("这个来源已停用，可以在设置中开启")
		return
	}
	if a.prefs.Demo {
		for _, t := range demoflow.All().Songs {
			if !strings.Contains(strings.ToLower(t.Title+" "+t.Artist), needle) {
				continue
			}
			visible := false
			for _, p := range []string{"netease", "bilibili", "youtube"} {
				if a.allowed(p) && (p == filter || filter == "all") && t.From[p] != demoflow.Missing {
					visible = true
				}
			}
			if !visible {
				continue
			}
			if item, ok := a.track("d:" + t.ID); ok {
				a.searchRows = append(a.searchRows, item)
			}
		}
		if len(a.searchRows) == 0 {
			a.route = "empty"
		}
		a.refresh()
		return
	}
	if filter == "bilibili" {
		a.notice = "B 站当前仅提供官方搜索入口，不返回未授权的音频流"
		a.refresh()
		return
	}
	if !a.device.Valid() {
		if len(a.searchRows) > 0 {
			a.notice = "当前只显示本地结果，连接服务后可在线搜索"
			a.refresh()
		} else {
			a.fail("尚未连接在线服务。可以连接服务，或只搜本地曲库")
		}
		return
	}
	actions := []string{}
	if (filter == "all" || filter == "netease") && a.allowed("netease") {
		actions = append(actions, sources.SearchNetEaseAction)
	}
	if (filter == "all" || filter == "youtube") && a.allowed("youtube") {
		actions = append(actions, sources.SearchYouTubeAction)
	}
	if len(actions) == 0 {
		a.fail("没有启用的搜索来源")
		return
	}
	a.searchBusy = true
	a.refresh()
	data := a.device
	account := a.accountEpoch
	go func() {
		type response struct {
			kind string
			data sources.Reply
			err  error
		}
		ch := make(chan response, len(actions))
		for _, kind := range actions {
			go func(k string) {
				p := ""
				if k == sources.SearchYouTubeAction {
					p = page
				}
				r, e := data.Call(a.ctx, sources.Call{Action: k, Query: q, Page: p})
				if e == nil && !r.OK && r.Error != "" {
					e = errors.New(r.Error)
				}
				ch <- response{k, r, e}
			}(kind)
		}
		list := []response{}
		for range actions {
			list = append(list, <-ch)
		}
		// Network completion order never decides visual order.
		slices.SortFunc(list, func(a, b response) int { return strings.Compare(a.kind, b.kind) })
		a.cx.Post(func() {
			if epoch != a.searchEpoch || account != a.accountEpoch || a.filter != filter || a.query != q {
				return
			}
			a.searchBusy = false
			var notes []string
			for _, x := range list {
				if x.err != nil {
					notes = append(notes, x.err.Error())
					continue
				}
				for _, t := range x.data.Tracks {
					item := a.addNetEase(t)
					if !slices.ContainsFunc(a.searchRows, func(e nativeTrack) bool { return e.ID == item.ID }) {
						a.searchRows = append(a.searchRows, item)
					}
				}
				for _, t := range x.data.Videos {
					if !t.Valid() {
						continue
					}
					item := a.addYouTube(t)
					if !slices.ContainsFunc(a.searchRows, func(e nativeTrack) bool { return e.ID == item.ID }) {
						a.searchRows = append(a.searchRows, item)
					}
				}
				if x.kind == sources.SearchYouTubeAction {
					a.searchNext = x.data.Next
				}
			}
			if len(notes) > 0 {
				a.problem = strings.Join(notes, "；")
			}
			if len(a.searchRows) == 0 && len(notes) == 0 && a.route == "result" {
				a.route = "empty"
			}
			a.refresh()
		})
	}()
}
