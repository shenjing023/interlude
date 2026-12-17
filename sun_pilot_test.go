package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/shenjing023/interlude/internal/catalog"
)

func startSunTest(t *testing.T, w, h int) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, pilotRoot,
		nsgotest.Size(core.Points(w), core.Points(h)),
		nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone,
			Lifecycle: core.LifecycleActive, Audio: true, NowPlaying: true}),
		nsgotest.AssetReader(func(_ context.Context, path string, _ func(int64, int64)) ([]byte, error) {
			return os.ReadFile(filepath.Join("resources", filepath.FromSlash(path)))
		}),
		func(a *nsgotest.App) {
			theme, _ := catalog.ThemeFor(catalog.Sun)
			a.AudioDurations = make(map[string]time.Duration, len(theme.Tracks))
			for _, song := range theme.Tracks {
				a.AudioDurations["asset:"+song.Asset] = song.Duration()
			}
		},
	)
}

func verifyNoWeb(t *testing.T, v *nsgotest.View) {
	t.Helper()
	if v.Kind == nsgotest.KindWeb {
		t.Fatal("pilot unexpectedly contains a WebView")
	}
	for _, child := range v.Children {
		verifyNoWeb(t, child)
	}
}

func TestSunPilotTouchAndTransport(t *testing.T) {
	a := startSunTest(t, 390, 844)
	root := a.Find("id:sun-player")
	for root.Parent != nil {
		root = root.Parent
	}
	verifyNoWeb(t, root)
	if a.Find("id:sun-landscape").Kind != nsgotest.KindCanvas {
		t.Fatal("landscape is not a native NSGo canvas")
	}
	text := func(id string) string { return a.Find("id:sun-" + id).Text }
	if got := text("title"); got != "日落之前" {
		t.Fatalf("initial title %q\n%s", got, a.Dump())
	}

	// Grab the actual sun then drag it to the middle of its arc; the time
	// changes on screen, but no audio opens until the user presses play.
	landscape := a.Find("id:sun-landscape").Frame.Size
	f := a.Touch("id:sun-scrub", core.Point{X: landscape.Width * .145, Y: landscape.Height * 278 / 740})
	f.Move(core.Point{X: landscape.Width / 2, Y: landscape.Height * 205 / 740})
	if got := text("elapsed"); got != "01:54" {
		t.Fatalf("sun preview shows %q, want 01:54", got)
	}
	f.Lift()
	if got := text("elapsed"); got != "01:54" || len(a.Players) != 0 {
		t.Fatalf("sun seek %q opened %d players", got, len(a.Players))
	}
	a.Press("id:sun-play")
	if len(a.Players) != 1 || !a.Players[0].Playing || a.Players[0].Position < time.Second*113 {
		t.Fatalf("shared audio core did not resume from the sun: %+v", a.Players)
	}

	slider := a.Find("id:sun-seek").Frame.Size
	f = a.Touch("id:sun-seek", core.Point{X: slider.Width * .15, Y: slider.Height / 2})
	f.Move(core.Point{X: slider.Width * .75, Y: slider.Height / 2})
	f.Lift()
	player := a.Players[0]
	if player.Position < 170*time.Second || player.Position > 173*time.Second || !slices.Contains(player.Commands, "seek") {
		t.Fatalf("slider did not seek real playback state: %+v", player)
	}
	a.MediaCommand(core.MediaCommand{Kind: core.MediaPause})
	if player.Playing || a.NowPlaying().Rate != 0 {
		t.Fatal("media command did not pause playback")
	}
	a.Press("id:sun-next")
	if got := text("title"); got != "小岛失眠" || len(a.Players) != 1 || !player.Closed {
		t.Fatalf("next while paused: %q, players %+v", got, a.Players)
	}
	f = a.Touch("id:sun-scrub", core.Point{X: 335, Y: 120})
	f.Move(core.Point{X: 82, Y: 125})
	f.Lift()
	if got := text("title"); got != "晚潮来信" || len(a.Players) != 1 {
		t.Fatalf("swipe while paused: %q, players %+v", got, a.Players)
	}
	a.Press("id:sun-queue-open")
	verifyNoWeb(t, a.Find("id:sun-queue"))
	a.Press("id:sun-track-0")
	if got := text("title"); got != "日落之前" || len(a.Players) != 2 || !a.Players[1].Playing {
		t.Fatalf("pick from queue: %q, players %+v", got, a.Players)
	}
	a.Press("id:sun-queue-open")
	a.Back()
	a.Find("id:sun-player")
}

func TestSunPilotSmallScreenAndCancelledSeek(t *testing.T) {
	a := startSunTest(t, 320, 568)
	a.Find("id:sun-play")
	v := a.Find("id:sun-seek").Frame.Size
	f := a.Touch("id:sun-seek", core.Point{X: v.Width / 2, Y: 20})
	f.Move(core.Point{X: v.Width * .8, Y: 20})
	f.Cancel()
	if got := a.Find("id:sun-elapsed").Text; got != "00:00" || len(a.Players) > 0 {
		t.Fatalf("cancelled scrub committed a position or opened audio: %q", got)
	}
	a.Press("id:sun-queue-open")
	a.Find("id:sun-mini")
	a.Press("id:sun-player-open")
	a.Find("id:sun-title")
}
