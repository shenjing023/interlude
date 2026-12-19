package main

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/audio/stream"
	"github.com/nsgo-dev/nsgo/core"
)

func main() {
	nsgo.Run(fullRoot, nsgo.WindowSize(390, 844))
}

type controller struct {
	cx               *core.Scope
	onState          func(problem string)
	nativeItem       *playbackItem
	nativeAdvance    func(dir int, play, ended bool)
	player           *audio.Player
	streamInput                 *stream.Input
	bufferTimer                 *time.Timer
	position                    time.Duration
	lastEvent                   time.Time
	playing, session, buffering bool
	gen                         uint64
}

const streamBufferTimeout = 8 * time.Second

func (p *controller) stopBufferTimer() {
	if p.bufferTimer != nil {
		p.bufferTimer.Stop()
		p.bufferTimer = nil
	}
}

func (p *controller) armBufferTimer(active uint64) {
	p.stopBufferTimer()
	if !p.buffering {
		return
	}
	p.bufferTimer = time.AfterFunc(streamBufferTimeout, func() {
		p.cx.Post(func() {
			if active == p.gen && p.playing && p.buffering {
				p.failed(errors.New("buffering timeout"))
			}
		})
	})
}

func (p *controller) ensure() {
	if p.player != nil {
		return
	}
	item := p.activeItem()
	if item.uri == "" {
		return
	}
	p.gen++
	active := p.gen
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
	p.buffering = p.streamInput != nil || strings.HasPrefix(item.uri, "http")
	p.player = audio.NewPlayer(p.cx, src, audio.PlayerOptions{
		OnLoad: func(duration time.Duration) {
			if active == p.gen && p.nativeItem != nil && duration > 0 {
				p.nativeItem.duration = duration
				p.publish()
				p.notify("")
			}
		},
		AudioSession:     core.AudioSessionPlayback,
		ProgressInterval: 200 * time.Millisecond,
		OnProgress: func(pos, _ time.Duration) {
			if active != p.gen {
				return
			}
			p.position = pos
			if p.buffering && pos > 0 {
				p.buffering = false
				p.stopBufferTimer()
				p.notify("")
				return
			}
			if time.Since(p.lastEvent) > 180*time.Millisecond {
				p.notify("")
			}
		},
		OnPause: func(reason audio.PauseReason) {
			if active != p.gen || reason != audio.PauseSystem {
				return
			}
			p.playing = false
			p.buffering = false
			p.stopBufferTimer()
			p.publish()
			p.notify("")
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
	p.stopBufferTimer()
	p.playing = false
	p.buffering = false
	log.Printf("native playback failed: %T", err)
	p.publish()
	p.notify("media unavailable")
}

func (p *controller) closePlayer() {
	p.gen++
	p.stopBufferTimer()
	if p.player != nil {
		p.player.Close()
		p.player = nil
	}
	if p.streamInput != nil {
		p.streamInput.Close()
		p.streamInput = nil
	}
	p.playing = false
	p.buffering = false
}

func (p *controller) set(v bool) {
	if v == p.playing {
		return
	}
	if v {
		p.ensure()
		if p.player == nil {
			return
		}
		p.session = true
		p.playing = true
		p.publish()
		g := p.gen
		p.armBufferTimer(g)
		p.player.Play(func(err error) {
			if err != nil && g == p.gen {
				p.failed(err)
			}
		})
	} else {
		p.stopBufferTimer()
		if p.player != nil {
			p.player.Pause()
		}
		p.playing = false
		p.buffering = false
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

func (p *controller) media(m core.MediaCommand) {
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
	p.notify("")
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

func (p *controller) notify(problem string) {
	if p.onState != nil {
		p.onState(problem)
		p.lastEvent = time.Now()
	}
}
