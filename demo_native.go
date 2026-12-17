//go:build !interlude_slim

package main

import (
	"errors"
	"math"
	"slices"
	"time"

	"github.com/shenjing023/interlude/internal/demoflow"
	"github.com/shenjing023/interlude/internal/localmedia"
)

type demoPlayback struct {
	ID         string `json:"id"`
	Source     string `json:"source"`
	Playing    bool   `json:"playing"`
	PositionMS int64  `json:"positionMs"`
	DurationMS int64  `json:"durationMs"`
}

func (p *controller) demoState() *demoPlayback {
	if p.demoPick.ID == "" {
		return nil
	}
	return &demoPlayback{ID: p.demoPick.ID, Source: p.demoPick.Source, Playing: p.playing, PositionMS: p.position.Milliseconds(), DurationMS: p.activeDuration().Milliseconds()}
}
func (p *controller) demoCommand(m providerMessage) {
	if p.pane != nil && p.pane.Get() != nil {
		p.reply(m.Request, errors.New("先关闭视频预览再播放音频"))
		return
	}
	switch m.Action {
	case "demo-play":
		selected := demoflow.Pick{ID: m.Item, Source: m.Provider}
		s, ok := demoflow.Resolve(selected)
		if !ok {
			p.reply(m.Request, errors.New("该演示来源没有可播放音频"))
			return
		}
		p.demoQueue = demoflow.BuildQueue(m.Picks)
		if slices.IndexFunc(p.demoQueue, func(e demoflow.Pick) bool { return e.ID == selected.ID }) < 0 {
			p.demoQueue = append([]demoflow.Pick{selected}, p.demoQueue...)
		}
		play := true
		if p.demoPick.ID == selected.ID && p.demoPick.Source != selected.Source {
			play = p.playing
		}
		if m.Play != nil {
			play = *m.Play
		}
		p.selectDemo(selected, s, play)
	case "demo-toggle":
		if p.demoPick.ID == "" {
			p.reply(m.Request, errors.New("先选择一首演示曲目"))
			return
		}
		p.set(!p.playing)
		p.send("state", true, "")
	case "demo-seek":
		if p.demoPick.ID == "" || math.IsNaN(m.Position) || m.Position < 0 || m.Position > 1 {
			p.reply(m.Request, errors.New("演示进度无效"))
			return
		}
		p.seek(time.Duration(m.Position * float64(p.activeDuration())))
		p.send("state", true, "")
	case "demo-queue":
		p.demoQueue = demoflow.BuildQueue(m.Picks)
	case "demo-stop":
		if p.demoPick.ID != "" {
			p.stopDemo()
		}
	default:
		p.reply(m.Request, errors.New("未知演示操作"))
		return
	}
	p.sendProvider(providerAnswer{Request: m.Request, OK: true, Demo: p.demoState()})
}
func (p *controller) selectDemo(q demoflow.Pick, s demoflow.Song, play bool) {
	same := p.demoPick.ID == q.ID
	if !same {
		p.closePlayer()
		p.position = 0
		p.demoTrack = s
		if p.localTrack.ID != "" {
			p.localTrack = localmedia.Song{}
			p.localLength = 0
			p.sendProvider(providerAnswer{Type: "local-state", OK: true})
		}
	}
	p.demoPick = q
	p.set(play)
	p.publish()
	p.send("state", true, "")
}
func (p *controller) stopDemo() {
	p.closePlayer()
	p.demoPick = demoflow.Pick{}
	p.demoTrack = demoflow.Song{}
	p.demoQueue = nil
	p.position = 0
	p.session = false
	p.cx.ClearNowPlaying()
	p.sendProvider(providerAnswer{Type: "demo-state", OK: true})
}
func (p *controller) nextDemo(dir int, play, ended bool) {
	q := p.demoQueue
	n := nextIndex(slices.IndexFunc(q, func(x demoflow.Pick) bool { return x.ID == p.demoPick.ID }), dir, len(q))
	if n < 0 {
		p.set(false)
		p.send("state", true, "")
		return
	}
	c := q[n]
	t, ok := demoflow.Resolve(c)
	if !ok {
		return
	}
	if c.ID == p.demoPick.ID {
		p.rewindSelected(play, ended)
		p.send("state", true, "")
		return
	}
	p.selectDemo(c, t, play)
}
