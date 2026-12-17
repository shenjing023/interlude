//go:build !interlude_slim

package main

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/demoflow"
)

func TestQueueAdvanceKeepsPauseForEveryMode(t *testing.T) {
	theme, _ := catalog.ThemeFor(catalog.Sun)
	var p *controller
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		p = &controller{cx: cx, theme: theme, index: theme.Order[0], order: slices.Clone(theme.Order)}
		p.initProviders(t.TempDir())
		cx.OnMediaCommand(p.media)
		return core.View{}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Audio: true, NowPlaying: true}))
	app.Settle()
	media := filepath.Join("internal", "localmedia", "testdata", "sine-and-bars.mp4")
	first, e := p.local.Import(media, "first.mp4", true)
	if e != nil {
		t.Fatal(e)
	}
	second, e := p.local.Import(media, "second.mp4", true)
	if e != nil {
		t.Fatal(e)
	}
	letter := demoflow.Pick{ID: "letter", Source: demoflow.Bilibili}
	island := demoflow.Pick{ID: "island", Source: demoflow.YouTube}
	demo, _ := demoflow.Resolve(letter)
	app.AudioDurations = map[string]time.Duration{}
	for _, track := range theme.Tracks {
		app.AudioDurations["asset:"+track.Asset] = track.Duration()
	}
	for _, track := range []demoflow.Song{demo, func() demoflow.Song { v, _ := demoflow.Resolve(island); return v }()} {
		app.AudioDurations["asset:"+track.Asset] = time.Duration(track.Seconds) * time.Second
	}
	for _, track := range p.local.Songs {
		app.AudioDurations[p.local.Path(track)] = time.Duration(track.LengthMS) * time.Millisecond
	}
	for _, tc := range []struct {
		name  string
		setup func()
		title string
	}{
		{"original", func() { p.selectTrack(theme.Order[0], 0, true) }, theme.Tracks[theme.Order[1]].Title},
		{"local", func() { p.selectLocal(first, true) }, second.Title},
		{"demo", func() { p.demoQueue = []demoflow.Pick{letter, island}; p.selectDemo(letter, demo, true) }, "小岛失眠"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app.Post(tc.setup)
			app.Settle()
			app.MediaCommand(core.MediaCommand{Kind: core.MediaPause})
			app.Settle()
			app.MediaCommand(core.MediaCommand{Kind: core.MediaNext})
			app.Settle()
			if p.playing || p.position != 0 || p.activeItem().title != tc.title {
				t.Fatalf("next must select paused item: playing=%v title=%s time=%v", p.playing, p.activeItem().title, p.position)
			}
			if actual := app.NowPlaying(); actual == nil || actual.Title != tc.title || actual.Rate != 0 {
				t.Fatalf("paused state not published: %+v", actual)
			}
			app.Post(func() { p.advance(1, true) })
			app.Settle()
			if !p.playing || p.position != 0 {
				t.Fatalf("end should continue playing: %v %v", p.playing, p.position)
			}
		})
	}
}
