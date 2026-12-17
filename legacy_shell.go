//go:build !interlude_slim

package main

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"path/filepath"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/demoflow"
	"github.com/shenjing023/interlude/internal/localmedia"
	"github.com/shenjing023/interlude/internal/sources"
	"github.com/shenjing023/interlude/internal/state"
	"github.com/shenjing023/interlude/internal/ui"
)

func root(cx *core.Scope) core.Node {
	dir := cx.DataDir()
	var filename string
	if dir != "" {
		filename = filepath.Join(dir, "interlude.json")
	}
	var s state.Local
	if filename != "" {
		var err error
		s, err = state.Read(filename)
		if err != nil {
			log.Printf("local preferences: %v", err)
		}
	}
	theme, err := catalog.Pick(s.LastTheme)
	if err != nil {
		log.Printf("theme entropy: %v", err)
		return core.Text{Content: "暂时无法选择界面。请重新打开间奏。"}
	}
	s.LastTheme = theme.Key
	if filename != "" {
		if err := state.Write(filename, s); err != nil {
			log.Printf("save launch theme: %v", err)
		}
	}
	switch theme.Key {
	case catalog.Orbit, catalog.Radio, catalog.Moon:
		cx.SetAppearance(core.AppearanceDark)
	default:
		cx.SetAppearance(core.AppearanceLight)
	}
	host, err := ui.Open(theme, s.Prefs)
	if err != nil {
		log.Printf("embedded interface: %v", err)
		return core.Text{Content: "无法打开本地界面。请重新打开间奏。"}
	}
	p := &controller{cx: cx, legacyState: legacyState{host: host, path: filename, prefs: s}, theme: theme, index: theme.Order[0], order: slices.Clone(theme.Order)}
	p.initProviders(dir)
	cx.Cleanup(func() { p.closePlayer(); host.Close() })
	cx.OnBackPress(func() bool {
		if p.pane.Get() != nil {
			p.pane.Set(nil)
			return true
		}
		if !p.uiReady || !p.canBack {
			return false
		}
		p.send("back", false, "")
		return true
	})
	cx.OnMediaCommand(p.media)
	audio.OnRouteChange(cx, func(route audio.RouteChange) {
		if route == audio.DeviceUnavailable && p.playing {
			p.set(false)
			p.send("state", true, "")
		}
	})
	return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{core.WebView{
		Source: core.WebSrc(host.URL), Ref: &p.view, StyleFunc: func() core.Style {
			if p.pane.Get() != nil {
				return core.Style{Display: core.DisplayNone}
			}
			return core.Style{FlexGrow: 1}
		},
		MessageOrigins: []string{host.Origin},
		OnMessageFrom: func(m core.WebMessage) {
			if m.Origin == host.Origin {
				p.receive(m.Data)
			}
		},
		OnError: func(_ error) { log.Printf("interlude local webview could not load") },
	}, core.Dynamic(p.officialPane)}}
}

type command struct {
	Type        string          `json:"type"`
	Token       string          `json:"token"`
	Index       int             `json:"index"`
	Position    float64         `json:"position"`
	Playing     bool            `json:"playing"`
	Seek        bool            `json:"seek"`
	Intent      string          `json:"intent,omitempty"`
	CanBack     bool            `json:"canBack"`
	Queue       []int           `json:"queue"`
	Preferences json.RawMessage `json:"preferences"`
	Provider    providerMessage `json:"provider"`
}
type response struct {
	Type     string  `json:"type"`
	Token    string  `json:"token"`
	Index    int     `json:"index"`
	Position float64 `json:"position"`
	Playing  bool    `json:"playing"`
	Force    bool    `json:"force,omitempty"`
	Error    string  `json:"error,omitempty"`
}

type legacyState struct {
	host             *ui.Host
	view             core.Ref
	path             string
	prefs            state.Local
	uiReady, canBack bool
	pane             *core.Signal[*providerPane]
	connectionFile   string
	device           sources.Device
	secureStore      core.Secrets
	providerCtx      context.Context
	cancelProviders  context.CancelFunc
	providerGen      uint64
	providerJobs     int
	authURL          string
	authExpires      time.Time
	local            *localmedia.Library
	localTrack       localmedia.Song
	localLength      time.Duration
	importBusy       bool
	demoPick         demoflow.Pick
	demoTrack        demoflow.Song
	demoQueue        []demoflow.Pick
}

func (p *controller) receive(raw string) {
	var m command
	if len(raw) > state.MaxPrefs+2048 || json.Unmarshal([]byte(raw), &m) != nil || m.Token != p.host.Token {
		return
	}
	switch m.Type {
	case "ready":
		p.uiReady = true
		p.canBack = m.CanBack
		p.send("state", true, "")
	case "navigation":
		p.canBack = m.CanBack
	case "refresh":
		p.send("state", true, "")
	case "provider":
		p.provider(m.Provider)
	case "preferences":
		if state.ValidPrefs(m.Preferences) && string(m.Preferences) != string(p.prefs.Prefs) {
			p.prefs.Prefs = m.Preferences
			if p.path != "" {
				if err := state.Write(p.path, p.prefs); err != nil {
					log.Printf("save local preferences: %v", err)
				}
			}
		}
	case "transport":
		track, ok := p.theme.Track(m.Index)
		if !p.uiReady || !ok || m.Position < 0 || m.Position > 1 || math.IsNaN(m.Position) {
			return
		}
		p.canBack = m.CanBack
		if p.pane != nil && p.pane.Get() != nil {
			return
		}
		if p.localTrack.ID != "" {
			if !m.Playing && m.Index == p.index {
				return
			}
			p.stopLocal()
		}
		if p.demoPick.ID != "" {
			if !m.Playing {
				return
			}
			p.stopDemo()
		}
		p.order = sanitizeOrder(p.theme, m.Queue)
		to := time.Duration(float64(track.Duration()) * m.Position)
		if m.Index != p.index {
			p.selectTrack(m.Index, to, m.Playing)
			return
		}
		if m.Seek || m.Intent == "seek" || m.Intent == "select" || (p.player == nil && m.Playing) {
			p.seek(to)
		}
		p.set(m.Playing)
	}
}

// The former WebView/native-provider shell stays available for the full
// build and regression tests; the narrow TSX pilot never imports it.
func (p *controller) legacyLoaded(duration time.Duration) {
	if p.localTrack.ID != "" && duration > 0 {
		p.localLength = duration
		p.publish()
		p.send("state", true, "")
	}
}

func (p *controller) legacyPaneOpen() bool { return p.pane != nil && p.pane.Get() != nil }

func (p *controller) legacyPlayback() (playbackItem, bool) {
	if p.demoPick.ID != "" {
		t := p.demoTrack
		return playbackItem{uri: "asset:" + t.Asset, title: t.Title, artist: t.Artist, album: "间奏 · 演示试听", duration: time.Duration(t.Seconds) * time.Second}, true
	}
	if p.localTrack.ID != "" {
		t := p.localTrack
		return playbackItem{uri: p.local.Path(t), title: t.Title, artist: "本地媒体", album: "间奏 · 本地曲库", duration: p.localLength}, true
	}
	return playbackItem{}, false
}

func (p *controller) legacyAdvance(dir int, play, ended bool) bool {
	if p.demoPick.ID != "" {
		p.nextDemo(dir, play, ended)
		return true
	}
	if p.localTrack.ID != "" {
		p.nextLocal(dir, play, ended)
		return true
	}
	return false
}

func (p *controller) legacyStop() bool {
	if p.demoPick.ID != "" {
		p.stopDemo()
		return true
	}
	if p.localTrack.ID != "" {
		p.stopLocal()
		return true
	}
	return false
}

func (p *controller) legacySend(kind string, force bool, problem string) {
	if !p.uiReady {
		return
	}
	t, _ := p.theme.Track(p.index)
	pos := 0.0
	if t.Duration() > 0 {
		pos = min(1, max(0, float64(p.position)/float64(t.Duration())))
	}
	playing := p.playing
	if p.demoPick.ID != "" {
		playing = false
		pos = 0
		if kind == "state" {
			p.sendProvider(providerAnswer{Type: "demo-state", OK: problem == "", Error: problem, Demo: p.demoState()})
			if !force {
				p.lastEvent = time.Now()
				return
			}
		}
	}
	if p.localTrack.ID != "" {
		playing = false
		pos = 0
		if kind == "state" {
			p.sendProvider(providerAnswer{Type: "local-state", OK: problem == "", Error: problem, Local: p.localState()})
			if !force {
				p.lastEvent = time.Now()
				return
			}
		}
	}
	raw, _ := json.Marshal(response{Type: kind, Token: p.host.Token, Index: p.index, Position: pos, Playing: playing, Force: force, Error: problem})
	p.view.PostMessage(string(raw))
	p.lastEvent = time.Now()
}
