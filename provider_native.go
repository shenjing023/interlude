package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"rsc.io/qr"

	"github.com/shenjing023/interlude/internal/demoflow"
	"github.com/shenjing023/interlude/internal/localmedia"
	"github.com/shenjing023/interlude/internal/sources"
)

type providerMessage struct {
	Request   int             `json:"request"`
	Action    string          `json:"action"`
	Provider  string          `json:"provider"`
	Text      string          `json:"text"`
	Page      string          `json:"page"`
	Item      string          `json:"item"`
	Secret    string          `json:"secret,omitempty"`
	Position  float64         `json:"position"`
	OnlyVideo bool            `json:"onlyVideo"`
	Confirmed bool            `json:"confirmed"`
	Picks     []demoflow.Pick `json:"picks"`
}

type providerAnswer struct {
	Type          string            `json:"type"`
	Token         string            `json:"token"`
	Request       int               `json:"request,omitempty"`
	OK            bool              `json:"ok"`
	Error         string            `json:"error,omitempty"`
	Configured    bool              `json:"configured,omitempty"`
	Server        string            `json:"server,omitempty"`
	QR            string            `json:"qr,omitempty"`
	Result        *sources.Reply    `json:"result,omitempty"`
	LibraryLocked bool              `json:"libraryLocked,omitempty"`
	Songs         []localmedia.Song `json:"songs,omitempty"`
	Local         *localPlayback    `json:"local,omitempty"`
	Demo          *demoPlayback     `json:"demo,omitempty"`
}

type localPlayback struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Playing    bool   `json:"playing"`
	PositionMS int64  `json:"positionMs"`
	DurationMS int64  `json:"durationMs"`
}

type providerPane struct {
	Video     sources.Video
	SearchURL string
	Provider  string
}

func (p *controller) initProviders(dir string) {
	p.pane = core.NewSignal[*providerPane](p.cx, nil)
	p.providerCtx, p.cancelProviders = context.WithCancel(context.Background())
	if dir != "" {
		if runtime.GOOS == "android" {
			p.secureStore = p.cx.Secrets()
			store := p.secureStore
			go func() {
				v, ok, err := store.Get("provider-connection-v1")
				if err != nil || !ok {
					return
				}
				var d sources.Device
				if json.Unmarshal([]byte(v), &d) != nil || !d.Valid() {
					return
				}
				p.cx.Post(func() {
					if p.providerGen == 0 {
						p.device = d
					}
				})
			}()
		} else {
			p.connectionFile = filepath.Join(dir, "sources-private.json")
			p.device = sources.LoadDevice(p.connectionFile)
		}
	}
	libraryDir := ""
	if dir != "" {
		libraryDir = filepath.Join(dir, "local-library")
	}
	p.local, _ = localmedia.Open(libraryDir)
	if p.local == nil {
		p.local = &localmedia.Library{}
	}
	p.cx.Effect(func() {
		if p.cx.Env().Lifecycle() != core.LifecycleActive && p.pane.Get() != nil {
			p.pane.Set(nil)
		}
	})
	p.cx.Cleanup(p.cancelProviders)
}

func (p *controller) sendProvider(r providerAnswer) {
	if !p.uiReady {
		return
	}
	r.Token = p.host.Token
	if r.Type == "" {
		r.Type = "provider"
	}
	b, err := json.Marshal(r)
	if err == nil {
		p.view.PostMessage(string(b))
	}
}
func (p *controller) reply(id int, err error) {
	r := providerAnswer{Request: id, OK: err == nil}
	if err != nil {
		r.Error = err.Error()
	}
	p.sendProvider(r)
}
func (p *controller) libraryAnswer(id int) {
	if p.local.ReadOnly() {
		p.sendProvider(providerAnswer{Request: id, Error: localmedia.ErrLibraryReadOnly.Error(), LibraryLocked: true})
		return
	}
	p.sendProvider(providerAnswer{Request: id, OK: true, Songs: p.local.Songs, Local: p.localState()})
}

func (p *controller) provider(m providerMessage) {
	if !p.uiReady || p.pane == nil || m.Request < 1 || len(m.Text) > 800 || len(m.Item) > 128 || len(m.Page) > 250 || len(m.Secret) > 128 {
		return
	}
	switch m.Action {
	case "demo-play", "demo-toggle", "demo-seek", "demo-queue", "demo-stop":
		p.demoCommand(m)
	case "config":
		p.sendProvider(providerAnswer{Request: m.Request, OK: true, Configured: p.device.Valid(), Server: p.device.URL})
	case "config-save":
		addr, err := sources.ValidateDeviceURL(m.Text)
		if err != nil {
			p.reply(m.Request, err)
			return
		}
		next := sources.Device{URL: addr, Code: strings.TrimSpace(m.Secret)}
		if !next.Valid() {
			p.reply(m.Request, errors.New("请输入部署间奏服务时设置的接入码"))
			return
		}
		p.saveConnection(m.Request, next)
	case "config-remove":
		p.saveConnection(m.Request, sources.Device{})
	case "video":
		video, err := sources.ParseVideo(m.Provider, m.Text)
		if err == nil {
			p.showProvider(&providerPane{Video: video, Provider: m.Provider})
		}
		p.reply(m.Request, err)
	case "official-search":
		u := sources.OfficialSearch(m.Provider, m.Text)
		if u == "" {
			p.reply(m.Request, errors.New("请输入要搜索的内容"))
			return
		}
		p.showProvider(&providerPane{SearchURL: u, Provider: m.Provider})
		p.reply(m.Request, nil)
	case "local-list":
		p.libraryAnswer(m.Request)
	case "local-import":
		p.importLocal(m)
	case "local-like", "local-remove":
		if p.importBusy {
			p.reply(m.Request, errors.New("文件正在导入，请稍候"))
			return
		}
		var err error
		if m.Action == "local-like" {
			err = p.local.Like(m.Item)
		} else {
			if p.localTrack.ID == m.Item {
				p.stopLocal()
			}
			err = p.local.Remove(m.Item)
		}
		if err != nil {
			p.reply(m.Request, err)
			return
		}
		p.libraryAnswer(m.Request)
	case "local-play":
		s, ok := p.local.Get(m.Item)
		if !ok {
			p.reply(m.Request, errors.New("曲目不存在"))
			return
		}
		p.selectLocal(s)
		p.libraryAnswer(m.Request)
	case "local-toggle", "local-next", "local-prev", "local-seek":
		if p.localTrack.ID == "" {
			p.reply(m.Request, errors.New("请先选择一首本地曲目"))
			return
		}
		switch m.Action {
		case "local-toggle":
			p.set(!p.playing)
		case "local-next":
			p.nextLocal(1)
		case "local-prev":
			p.nextLocal(-1)
		case "local-seek":
			if !math.IsNaN(m.Position) && m.Position >= 0 && m.Position <= 1 {
				p.seek(time.Duration(m.Position * float64(p.activeDuration())))
			}
		}
		p.libraryAnswer(m.Request)
	case "auth-open":
		if p.authURL == "" || time.Now().After(p.authExpires) {
			p.reply(m.Request, errors.New("二维码已过期，请重新获取"))
			return
		}
		// Explicit device authorization, never used for opening media.
		p.cx.OpenURL(p.authURL, func(ok bool) {
			if !ok {
				p.reply(m.Request, errors.New("系统无法打开网易云授权页；也可以用另一台设备扫码"))
				return
			}
			p.reply(m.Request, nil)
		})
	case "capabilities", "auth-start", "auth-status", "auth-logout", "netease-my", "netease-recommend", "netease-daily", "netease-playlist", "netease-search", "youtube-search":
		p.callProvider(m)
	default:
		p.reply(m.Request, errors.New("不支持此操作"))
	}
}

func (p *controller) persistConnection(next sources.Device) error {
	if runtime.GOOS != "android" {
		return sources.SaveDevice(p.connectionFile, next)
	}
	var err error
	if next.URL == "" {
		err = p.secureStore.Delete("provider-connection-v1")
	} else {
		var data []byte
		data, err = json.Marshal(next)
		if err == nil {
			err = p.secureStore.Set("provider-connection-v1", string(data))
		}
	}
	if err != nil {
		return errors.New("无法写入 Android 安全存储")
	}
	return nil
}

func (p *controller) saveConnection(request int, next sources.Device) {
	previous := p.device
	if err := p.persistConnection(next); err != nil {
		p.reply(request, err)
		return
	}
	p.providerGen++
	p.device = next
	p.authURL = ""
	p.authExpires = time.Time{}
	if previous.Valid() && previous.Session != "" {
		go func() {
			if _, err := previous.Call(p.providerCtx, sources.Call{Action: "auth-logout"}); err != nil { /* stale server session expires */
			}
		}()
	}
	p.sendProvider(providerAnswer{Request: request, OK: true, Configured: next.Valid(), Server: next.URL})
}

func (p *controller) callProvider(m providerMessage) {
	d := p.device
	gen := p.providerGen
	// Both local bridge and backend have their own bounded concurrency.
	if p.providerJobs >= 3 {
		p.reply(m.Request, errors.New("上一项请求还没结束，请稍候"))
		return
	}
	p.providerJobs++
	go func() {
		r, err := d.Call(p.providerCtx, sources.Call{Action: m.Action, Query: m.Text, Page: m.Page, ID: m.Item})
		p.cx.Post(func() {
			p.providerJobs--
			if p.providerGen != gen {
				p.reply(m.Request, errors.New("连接已更改"))
				return
			}
			if err != nil {
				p.reply(m.Request, err)
				return
			}
			if m.Action == "auth-start" && r.Session != "" && r.OK {
				d.Session = r.Session
				if err := p.persistConnection(d); err != nil {
					p.reply(m.Request, err)
					return
				}
				p.device = d
			}
			if m.Action == "auth-logout" && r.OK {
				p.providerGen++
				p.authURL = ""
				p.authExpires = time.Time{}
				d.Session = ""
				p.device = d
				if err := p.persistConnection(d); err != nil {
					p.reply(m.Request, err)
					return
				}
			}
			qrcode := ""
			if (m.Action == "auth-start" || m.Action == "auth-status") && r.OK && r.AuthStatus == "waiting" && sources.ValidAuthURL(r.AuthURL) {
				if v, err := qr.Encode(r.AuthURL, qr.M); err == nil {
					qrcode = "data:image/png;base64," + base64.StdEncoding.EncodeToString(v.PNG())
					p.authURL = r.AuthURL
					p.authExpires = time.Unix(r.ExpiresAt, 0)
				}
			} else if m.Action == "auth-status" && r.AuthStatus != "waiting" {
				p.authURL = ""
			}
			// Do not disclose platform or gateway credentials to the HTML.
			r.Session, r.AuthURL, r.Stream = "", "", ""
			p.sendProvider(providerAnswer{Request: m.Request, OK: r.OK, Error: r.Error, Result: &r, QR: qrcode})
		})
	}()
}

func (p *controller) importLocal(m providerMessage) {
	if p.local.ReadOnly() {
		p.libraryAnswer(m.Request)
		return
	}
	if p.importBusy {
		p.reply(m.Request, errors.New("另一个文件正在导入"))
		return
	}
	if m.OnlyVideo && !m.Confirmed {
		p.reply(m.Request, errors.New("请先确认你有权处理这份视频"))
		return
	}
	p.importBusy = true
	types := []string{".mp3", ".m4a", ".wav", ".flac"}
	if m.OnlyVideo {
		types = []string{".mp4", ".mov"}
	}
	p.cx.PickFiles(core.PickFilesOptions{Types: types}, func(f []core.File, err error) {
		if err != nil || len(f) == 0 {
			p.importBusy = false
			if err != nil {
				p.reply(m.Request, errors.New("文件选择器暂不可用"))
				return
			}
			p.libraryAnswer(m.Request)
			return
		}
		file := f[0]
		shadow := p.local.Clone()
		go func() {
			if file.Temporary {
				defer os.Remove(file.Path)
			}
			_, err := shadow.Import(file.Path, file.Name, m.OnlyVideo)
			p.cx.Post(func() {
				p.importBusy = false
				if err != nil {
					p.reply(m.Request, localmedia.PublicError(err))
					return
				}
				p.local = shadow
				p.libraryAnswer(m.Request)
			})
		}()
	})
}

func (p *controller) localState() *localPlayback {
	if p.localTrack.ID == "" {
		return nil
	}
	return &localPlayback{
		ID: p.localTrack.ID, Title: p.localTrack.Title, Playing: p.playing,
		PositionMS: p.position.Milliseconds(), DurationMS: p.activeDuration().Milliseconds(),
	}
}
func (p *controller) selectLocal(s localmedia.Song) {
	if p.demoPick.ID != "" {
		p.stopDemo()
	}
	if s.ID != "" && s.ID == p.localTrack.ID {
		p.set(true)
		p.send("state", true, "")
		return
	}
	p.closePlayer()
	p.localTrack = s
	p.localLength = time.Duration(s.LengthMS) * time.Millisecond
	p.position = 0
	p.set(true)
	p.send("state", true, "")
}
func (p *controller) stopLocal() {
	p.closePlayer()
	p.localTrack = localmedia.Song{}
	p.localLength = 0
	p.position = 0
	p.session = false
	p.cx.ClearNowPlaying()
	p.sendProvider(providerAnswer{Type: "local-state", OK: true})
	p.send("state", true, "")
}
func (p *controller) nextLocal(dir int) {
	tracks := p.local.Songs
	if len(tracks) == 0 {
		p.stopLocal()
		return
	}
	old := slices.IndexFunc(tracks, func(s localmedia.Song) bool { return s.ID == p.localTrack.ID })
	if old < 0 {
		old = 0
		dir = 0
	}
	if len(tracks) == 1 && old == 0 && tracks[0].ID == p.localTrack.ID {
		p.seek(0)
		p.set(true)
		p.send("state", true, "")
		return
	}
	p.selectLocal(tracks[(old+dir+len(tracks))%len(tracks)])
}
func (p *controller) activeDuration() time.Duration {
	if p.demoPick.ID != "" {
		return time.Duration(p.demoTrack.Seconds) * time.Second
	}
	if p.localTrack.ID != "" {
		return p.localLength
	}
	t, _ := p.theme.Track(p.index)
	return t.Duration()
}

func (p *controller) showProvider(pane *providerPane) {
	p.set(false)
	p.send("state", true, "")
	if p.session {
		p.session = false
		p.cx.ClearNowPlaying()
	}
	p.pane.Set(pane)
}

type paneAccess struct {
	provider string
	search   bool
}

func (a paneAccess) WebHosts() []string {
	if !a.search {
		return []string{sources.AppIdentity}
	}
	if a.provider == sources.Bilibili {
		return []string{"search.bilibili.com", "www.bilibili.com", "m.bilibili.com"}
	}
	return []string{"www.youtube.com", "m.youtube.com"}
}
func (a paneAccess) WebSchemes() []string { return nil }
func (a paneAccess) Allows(r core.AccessRequest) bool {
	if r.Permission != core.AccessWebView || r.Method == core.AccessMedia || r.Method == core.AccessCookies {
		return false
	}
	u, e := url.Parse(r.Resource)
	return e == nil && u.Scheme == "https" && slices.Contains(a.WebHosts(), u.Host)
}

func (p *controller) officialPane(cx *core.Scope) core.Node {
	pane := p.pane.Get()
	if pane == nil {
		return nil
	}
	cx.ProvideAccess(paneAccess{provider: pane.Provider, search: pane.SearchURL != ""})
	label := "YouTube"
	if pane.Provider == sources.Bilibili {
		label = "B 站"
	}
	src := core.WebSrc(pane.SearchURL)
	heading := "站内查看 " + label + " 官方搜索页"
	if pane.Video.Valid() {
		heading = label + " · 官方视频备选（前台）"
		src = core.WebHTML(embeddedVideo(pane.Video), "https://"+sources.AppIdentity+"/")
	}
	w := core.WebView{
		Source: src, MessageOrigins: []string{"https://no-bridge.invalid"},
		Incognito: true, Style: core.Style{FlexGrow: 1},
		OnError: func(_ error) {
			p.pane.Set(nil)
			p.sendProvider(providerAnswer{Type: "video-error", Error: "官方页面暂不可用，可能受网络或地区限制"})
		},
	}
	if pane.SearchURL != "" {
		biliHosts := []string{"*.bilibili.com", "*.hdslb.com", "*.bilivideo.com", "*.bilivideo.cn", "*.biliapi.net"}
		if pane.Provider == sources.Bilibili {
			w.Subresources = &core.WebSubresources{Hosts: biliHosts, Schemes: []string{"https"}}
		}
		w.OnLoadStart = func(n core.WebNavigation) {
			video, err := sources.ParseVideo(pane.Provider, n.URL)
			if err == nil {
				p.showProvider(&providerPane{Video: video, Provider: pane.Provider})
			}
		}
	}
	return core.View{Class: "flex-col flex-1 bg-zinc-950", Children: []core.Node{
		core.View{Class: "flex-row items-center gap-3 p-3 bg-zinc-900", Children: []core.Node{
			core.View{Class: "px-3 py-2", OnPress: func(core.PressEvent) { p.pane.Set(nil) }, Children: []core.Node{core.Text{Class: "text-white", Content: "‹ 返回间奏"}}},
			core.Text{Class: "text-zinc-300 text-sm", Content: heading},
		}},
		w,
	}}
}

func embeddedVideo(v sources.Video) string {
	if !v.Valid() {
		return ""
	}
	origin := "https://www.youtube.com"
	if v.Provider == sources.Bilibili {
		origin = "https://player.bilibili.com"
	}
	return fmt.Sprintf(`<!doctype html><html lang="zh-CN"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="strict-origin-when-cross-origin">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; frame-src %s; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
<style>body{margin:0;background:#121214;color:#e8e4da;font:14px system-ui}main{padding:14px}iframe{width:100%%;aspect-ratio:16/9;min-height:200px;border:0;display:block}p{color:#ada8a1;line-height:1.5;margin:18px 0}</style>
<main><iframe title="平台官方视频播放器" src="%s" referrerpolicy="strict-origin-when-cross-origin" allow="encrypted-media; fullscreen" allowfullscreen></iframe><p>这是官方视频备选。仅在当前页面播放；返回或切到后台会关闭。平台可能限制此视频嵌入。</p></main></html>`, origin, html.EscapeString(v.Embed()))
}
