package main

import (
	"encoding/json"
	"log"
	"math"
	"path/filepath"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/state"
	"github.com/shenjing023/interlude/internal/ui"
)

func main() {
	nsgo.Run(root, nsgo.WindowSize(390, 820))
}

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
	p := &controller{cx: cx, host: host, theme: theme, path: filename, prefs: s, index: theme.Order[0], order: slices.Clone(theme.Order)}
	cx.Cleanup(func() { p.closePlayer(); host.Close() })
	cx.OnBackPress(func() bool {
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
	return core.WebView{
		Source: core.WebSrc(host.URL), Ref: &p.view, Style: core.Style{FlexGrow: 1},
		MessageOrigins: []string{host.Origin},
		OnMessageFrom: func(m core.WebMessage) {
			if m.Origin == host.Origin {
				p.receive(m.Data)
			}
		},
		OnError: func(err error) { log.Printf("interlude webview: %v", err) },
	}
}

type command struct {
	Type        string          `json:"type"`
	Token       string          `json:"token"`
	Index       int             `json:"index"`
	Position    float64         `json:"position"`
	Playing     bool            `json:"playing"`
	Seek        bool            `json:"seek"`
	CanBack     bool            `json:"canBack"`
	Queue       []int           `json:"queue"`
	Preferences json.RawMessage `json:"preferences"`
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

type controller struct {
	cx                                 *core.Scope
	host                               *ui.Host
	theme                              catalog.Theme
	view                               core.Ref
	player                             *audio.Player
	path                               string
	prefs                              state.Local
	index                              int
	order                              []int
	position                           time.Duration
	lastEvent                          time.Time
	startAt                            time.Time
	uiReady, canBack, playing, session bool
	gen                                uint64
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
	case "refresh":
		p.send("state", true, "")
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
		p.order = sanitizeOrder(p.theme, m.Queue)
		to := time.Duration(float64(track.Duration()) * m.Position)
		if m.Index != p.index {
			p.selectTrack(m.Index, to, m.Playing)
			return
		}
		if m.Seek || (p.player == nil && m.Playing) {
			p.seek(to)
		}
		p.set(m.Playing)
	}
}

func sanitizeOrder(theme catalog.Theme, in []int) []int {
	if len(in) == 0 || len(in) > len(theme.Tracks) {
		return slices.Clone(theme.Order)
	}
	out := make([]int, 0, len(in))
	for _, index := range in {
		if _, ok := theme.Track(index); ok && !slices.Contains(out, index) {
			out = append(out, index)
		}
	}
	if len(out) == 0 {
		return slices.Clone(theme.Order)
	}
	return out
}

func (p *controller) selectTrack(index int, to time.Duration, play bool) {
	if _, ok := p.theme.Track(index); !ok {
		return
	}
	p.closePlayer()
	p.index = index
	p.seek(to)
	p.set(play)
	p.publish()
}
func (p *controller) ensure() {
	if p.player != nil {
		return
	}
	t, _ := p.theme.Track(p.index)
	p.gen++
	active := p.gen
	p.player = audio.NewPlayer(p.cx, audio.Source{URI: "asset:" + t.Asset}, audio.PlayerOptions{
		AudioSession:     core.AudioSessionPlayback,
		ProgressInterval: 350 * time.Millisecond,
		OnProgress: func(pos, _ time.Duration) {
			if active != p.gen {
				return
			}
			p.position = pos
			if time.Since(p.lastEvent) > 570*time.Millisecond {
				p.send("state", false, "")
			}
		},
		OnPause: func(reason audio.PauseReason) {
			if active != p.gen || reason != audio.PauseSystem {
				return
			}
			p.playing = false
			p.publish()
			p.send("state", true, "")
		},
		OnEnd: func() {
			if active != p.gen || !p.playing {
				return
			}
			if len(p.order) == 1 {
				p.seek(0)
				p.player.Play(nil)
				p.publish()
				p.send("state", true, "")
				return
			}
			p.selectTrack(p.next(1), 0, true)
			p.send("state", true, "")
		},
		OnError: func(err error) {
			if active == p.gen {
				p.failed(err)
			}
		},
	})
	if p.position != 0 {
		p.player.Seek(p.position)
	}
}
func (p *controller) failed(err error) {
	if !p.playing {
		return
	}
	p.playing = false
	log.Printf("play original demo: %v", err)
	p.publish()
	p.send("state", true, "media unavailable")
}
func (p *controller) closePlayer() {
	p.gen++
	if p.player != nil {
		p.player.Close()
		p.player = nil
	}
	p.playing = false
}
func (p *controller) set(v bool) {
	if v == p.playing {
		return
	}
	if v {
		p.ensure()
		p.session = true
		p.playing = true
		p.startAt = time.Now()
		p.publish()
		g := p.gen
		p.player.Play(func(err error) {
			if err != nil && g == p.gen {
				p.failed(err)
			}
		})
	} else {
		if p.player != nil {
			p.player.Pause()
		}
		p.playing = false
		p.publish()
	}
}
func (p *controller) seek(position time.Duration) {
	t, _ := p.theme.Track(p.index)
	p.position = min(max(0, position), t.Duration())
	if p.player != nil {
		p.player.Seek(p.position)
	}
	p.publish()
}
func (p *controller) next(dir int) int {
	s := p.order
	if len(s) == 0 {
		return p.theme.Step(p.index, dir)
	}
	i := slices.Index(s, p.index)
	if i < 0 {
		return s[0]
	}
	return s[(i+dir+len(s))%len(s)]
}
func (p *controller) media(m core.MediaCommand) {
	switch m.Kind {
	case core.MediaPlay:
		p.set(true)
	case core.MediaPause:
		p.set(false)
	case core.MediaTogglePlayPause:
		p.set(!p.playing)
	case core.MediaStop:
		p.closePlayer()
		p.position = 0
		p.session = false
		p.cx.ClearNowPlaying()
	case core.MediaNext:
		p.selectTrack(p.next(1), 0, p.playing)
	case core.MediaPrevious:
		p.selectTrack(p.next(-1), 0, p.playing)
	case core.MediaSeek:
		p.seek(m.Position)
	default:
		return
	}
	p.send("state", true, "")
}
func (p *controller) publish() {
	if !p.session {
		return
	}
	t, _ := p.theme.Track(p.index)
	rate := float32(0)
	if p.playing {
		rate = 1
	}
	p.cx.SetNowPlaying(core.NowPlaying{
		Title: t.Title, Artist: t.Artist, Album: "间奏 · 本地示例", Duration: t.Duration(), Position: p.position, Rate: rate,
		Commands: []core.MediaCommandKind{core.MediaPlay, core.MediaPause, core.MediaTogglePlayPause, core.MediaStop, core.MediaNext, core.MediaPrevious, core.MediaSeek},
	})
}
func (p *controller) send(kind string, force bool, problem string) {
	if !p.uiReady {
		return
	}
	t, _ := p.theme.Track(p.index)
	pos := 0.0
	if t.Duration() > 0 {
		pos = min(1, max(0, float64(p.position)/float64(t.Duration())))
	}
	raw, _ := json.Marshal(response{Type: kind, Token: p.host.Token, Index: p.index, Position: pos, Playing: p.playing, Force: force, Error: problem})
	p.view.PostMessage(string(raw))
	p.lastEvent = time.Now()
}
