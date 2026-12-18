package main

import (
	"context"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/audio/stream"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/shenjing023/interlude/internal/catalog"
)

func main() {
	nsgo.Run(fullRoot, nsgo.WindowSize(390, 844))
}

type controller struct {
	legacyState
	cx               *core.Scope
	theme            catalog.Theme
	onState          func(problem string)
	nativeItem       *playbackItem
	nativeAdvance    func(dir int, play, ended bool)
	player           *audio.Player
	streamInput      *stream.Input
	index            int
	order            []int
	position         time.Duration
	lastEvent        time.Time
	playing, session bool
	gen              uint64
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
	p.gen++
	active := p.gen
	item := p.activeItem()
	src := audio.Source{URI: item.uri}
	if len(item.headers) > 0 && strings.HasPrefix(item.uri, "http") {
		name := "audio.m4a"
		if item.ext != "" {
			name = "audio." + strings.TrimPrefix(item.ext, ".")
		}
		if in, err := stream.Open(context.Background(), stream.Source{
			URI:     item.uri,
			Headers: item.headers,
			Name:    name,
		}); err == nil {
			p.streamInput = in
			src = in.Source
		} else {
			log.Printf("stream proxy open failed: %v", err)
		}
	}
	p.player = audio.NewPlayer(p.cx, src, audio.PlayerOptions{
		OnLoad: func(duration time.Duration) {
			if active == p.gen {
				if p.nativeItem != nil && duration > 0 {
					p.nativeItem.duration = duration
					p.publish()
					p.send("state", true, "")
				} else {
					p.legacyLoaded(duration)
				}
			}
		},
		AudioSession:     core.AudioSessionPlayback,
		ProgressInterval: 200 * time.Millisecond,
		OnProgress: func(pos, _ time.Duration) {
			if active != p.gen {
				return
			}
			p.position = pos
			if time.Since(p.lastEvent) > 180*time.Millisecond {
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
			p.advance(1, true)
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
	log.Printf("native playback failed: %T", err)
	p.publish()
	p.send("state", true, "media unavailable")
}
func (p *controller) closePlayer() {
	p.gen++
	if p.player != nil {
		p.player.Close()
		p.player = nil
	}
	if p.streamInput != nil {
		p.streamInput.Close()
		p.streamInput = nil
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
	p.position = min(max(0, position), p.activeDuration())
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
	return s[nextIndex(slices.Index(s, p.index), dir, len(s))]
}
func (p *controller) media(m core.MediaCommand) {
	if p.legacyPaneOpen() {
		return
	}
	switch m.Kind {
	case core.MediaPlay:
		p.set(true)
	case core.MediaPause:
		p.set(false)
	case core.MediaTogglePlayPause:
		p.set(!p.playing)
	case core.MediaStop:
		p.stopCurrent()
		return
	case core.MediaNext:
		p.advance(1, false)
		return
	case core.MediaPrevious:
		p.advance(-1, false)
		return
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
	t := p.activeItem()
	rate := float32(0)
	if p.playing {
		rate = 1
	}
	p.cx.SetNowPlaying(core.NowPlaying{
		Title: t.title, Artist: t.artist, Album: t.album, Duration: t.duration, Position: p.position, Rate: rate,
		Commands: []core.MediaCommandKind{core.MediaPlay, core.MediaPause, core.MediaTogglePlayPause, core.MediaStop, core.MediaNext, core.MediaPrevious, core.MediaSeek},
	})
}
func (p *controller) send(kind string, force bool, problem string) {
	if p.onState != nil {
		if kind == "state" {
			p.onState(problem)
			p.lastEvent = time.Now()
		}
		return
	}

	p.legacySend(kind, force, problem)
}
