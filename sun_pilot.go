package main

import (
	"embed"
	"math"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/shenjing023/interlude/internal/catalog"
)

//go:embed nativeui/*.tsx nativeui/*.ts resources/fonts/sun-ink.woff nsgo.yaml
var sunSource embed.FS

var sunRoot = compiler.App(sunSource, "nativeui/App.tsx")
var sunKey = core.NewKey[*sunPilot]("interlude.sunPilot", nil)

type pilotFrame struct {
	Index                 int
	Position, Duration    float64 // seconds, from the existing Go player
	Playing, Queue, Liked bool
	Problem               string
}

type pilotSong struct {
	Index, Art    int
	Title, Artist string
	Seconds       int
}

type sunPilot struct {
	cx    *core.Scope
	p     *controller
	state *core.Signal[pilotFrame]
	queue bool
	likes uint16
}

var sunArtwork = []int{0, 1, 2, 0, 1, 2, 0, 2}

func (s *sunPilot) update(problem string) {
	s.state.Set(pilotFrame{
		Index: s.p.index, Position: s.p.position.Seconds(), Duration: s.p.activeDuration().Seconds(),
		Playing: s.p.playing, Queue: s.queue, Liked: s.likes&(1<<s.p.index) != 0, Problem: problem,
	})
}

func (s *sunPilot) showQueue(open bool) {
	s.queue = open
	color := core.StatusBarLight
	if open {
		color = core.StatusBarDark
	}
	s.cx.SetStatusBar(core.StatusBarSetting{Foreground: color})
	s.update("")
}

func newSunPilot(cx *core.Scope, theme catalog.Theme) *sunPilot {
	p := &controller{cx: cx, theme: theme, index: theme.Order[0], order: slices.Clone(theme.Order)}
	s := &sunPilot{cx: cx, p: p, state: core.NewSignal(cx, pilotFrame{})}
	p.onState = s.update
	cx.Cleanup(p.closePlayer)
	cx.OnMediaCommand(p.media)
	cx.OnBackPress(func() bool {
		if !s.queue {
			return false
		}
		s.showQueue(false)
		return true
	})
	audio.OnRouteChange(cx, func(route audio.RouteChange) {
		if route == audio.DeviceUnavailable && p.playing {
			p.media(core.MediaCommand{Kind: core.MediaPause})
		}
	})
	s.showQueue(false)
	return s
}

func pilotRoot(cx *core.Scope) core.Node {
	theme, ok := catalog.ThemeFor(catalog.Sun)
	if !ok || len(theme.Order) == 0 {
		return core.Text{Content: "逐日示例不可用"}
	}
	cx.SetAppearance(core.AppearanceDark)
	s := newSunPilot(cx, theme)
	inner := cx.Child()
	var node core.Node
	inner.Run(func() {
		sunKey.Provide(inner, s)
		node = sunRoot(inner)
	})
	return node
}

func (s *sunPilot) songs() []pilotSong {
	items := make([]pilotSong, 0, len(s.p.order))
	for _, index := range s.p.order {
		if track, ok := s.p.theme.Track(index); ok {
			art := 0
			if index < len(sunArtwork) {
				art = sunArtwork[index]
			}
			items = append(items, pilotSong{Index: index, Title: track.Title, Artist: track.Artist, Seconds: track.Seconds, Art: art})
		}
	}
	return items
}

func (s *sunPilot) seek(fraction float64) {
	if math.IsNaN(fraction) || math.IsInf(fraction, 0) || fraction < 0 || fraction > 1 {
		return
	}
	s.p.media(core.MediaCommand{Kind: core.MediaSeek, Position: time.Duration(fraction * float64(s.p.activeDuration()))})
}

func (s *sunPilot) selectSong(index int) {
	if _, ok := s.p.theme.Track(index); !ok {
		return
	}
	if index == s.p.index {
		s.p.set(true)
	} else {
		s.p.selectTrack(index, 0, true)
	}
	s.showQueue(false)
}

func init() {
	tsx.RegisterFunctions("interlude/player", map[string]any{
		"readFrame": func(cx *core.Scope) pilotFrame { return sunKey.Use(cx).state.Get() },
		"readSongs": func(cx *core.Scope) []pilotSong { return sunKey.Use(cx).songs() },
		"toggle": func(cx *core.Scope) {
			sunKey.Use(cx).p.media(core.MediaCommand{Kind: core.MediaTogglePlayPause})
		},
		"previous": func(cx *core.Scope) {
			sunKey.Use(cx).p.media(core.MediaCommand{Kind: core.MediaPrevious})
		},
		"next": func(cx *core.Scope) {
			sunKey.Use(cx).p.media(core.MediaCommand{Kind: core.MediaNext})
		},
		"seek":       func(cx *core.Scope, fraction float64) { sunKey.Use(cx).seek(fraction) },
		"openQueue":  func(cx *core.Scope, open bool) { sunKey.Use(cx).showQueue(open) },
		"selectSong": func(cx *core.Scope, index int) { sunKey.Use(cx).selectSong(index) },
		"like": func(cx *core.Scope) {
			s := sunKey.Use(cx)
			s.likes ^= 1 << s.p.index
			s.update("")
		},
	})
}
