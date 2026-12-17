//go:build !interlude_slim

package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/shenjing023/interlude/internal/ui"
	"slices"
	"testing"
	"time"

	"github.com/shenjing023/interlude/internal/catalog"
)

func TestQueueRejectsUnknownIDsAndKeepsOrder(t *testing.T) {
	theme, _ := catalog.ThemeFor(catalog.Moon)
	if got := sanitizeOrder(theme, []int{2, 2, 0}); !slices.Equal(got, []int{2, 0}) {
		t.Fatal(got)
	}
	if got := sanitizeOrder(theme, []int{-20, 10}); !slices.Equal(got, theme.Order) {
		t.Fatal(got)
	}
	p := &controller{theme: theme, index: 2, order: []int{2, 0}}
	if p.next(1) != 0 || p.next(-1) != 0 {
		t.Fatalf("incorrect wrapped queue: %+v", p.order)
	}
}

func TestNativeTransportPublishesMediaStateWithBundledAudio(t *testing.T) {
	theme, _ := catalog.ThemeFor(catalog.Sun)
	var p *controller
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		p = &controller{cx: cx, theme: theme, legacyState: legacyState{host: &ui.Host{Token: "fixture"}}, order: slices.Clone(theme.Order)}
		cx.OnMediaCommand(p.media)
		return core.View{}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Audio: true, NowPlaying: true}))
	durations := map[string]time.Duration{}
	for _, song := range theme.Tracks {
		durations["asset:"+song.Asset] = song.Duration()
	}
	app.AudioDurations = durations
	app.Post(func() {
		p.receive("{\"type\":\"ready\",\"token\":\"fixture\"}")
		p.receive("{\"type\":\"transport\",\"token\":\"incorrect\",\"index\":0,\"position\":0.25,\"playing\":true}")
	})
	app.Settle()
	if len(app.Players) != 0 {
		t.Fatal("untrusted local bridge command opened a player")
	}
	app.Post(func() {
		p.receive("{\"type\":\"transport\",\"token\":\"fixture\",\"index\":0,\"position\":0.25,\"playing\":true}")
	})
	app.Settle()
	if len(app.Players) != 1 || !app.Players[0].Playing || app.Players[0].Source.URI != "asset:audio/sun-00.mp3" {
		t.Fatalf("expected bundled audio from native player: %+v", app.Players)
	}
	if info := app.NowPlaying(); info == nil || info.Title != theme.Tracks[0].Title || info.Rate != 1 {
		t.Fatalf("unexpected system metadata: %+v", info)
	}
	app.MediaCommand(core.MediaCommand{Kind: core.MediaSeek, Position: 42 * time.Second})
	app.Settle()
	if got := app.Players[0].Position; got < 42*time.Second || got > 43*time.Second {
		t.Fatal(got)
	}
	app.MediaCommand(core.MediaCommand{Kind: core.MediaNext})
	app.Settle()
	if len(app.Players) != 2 || !app.Players[0].Closed || !app.Players[1].Playing {
		t.Fatalf("wrong next-track handoff: %+v", app.Players)
	}
	app.MediaCommand(core.MediaCommand{Kind: core.MediaPause})
	app.Settle()
	if app.Players[1].Playing || app.NowPlaying().Rate != 0 {
		t.Fatal("system pause did not stop playback")
	}
}
