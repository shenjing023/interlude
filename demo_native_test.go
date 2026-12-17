//go:build !interlude_slim

package main

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/demoflow"
	"github.com/shenjing023/interlude/internal/ui"
)

func TestDemoSelectionAndSameSongSourceHandoff(t *testing.T) {
	theme, _ := catalog.ThemeFor(catalog.Sun)
	var p *controller
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		p = &controller{cx: cx, host: &ui.Host{Token: "fixture"}, theme: theme, index: theme.Order[0], order: slices.Clone(theme.Order), uiReady: true}
		p.initProviders(t.TempDir())
		cx.OnMediaCommand(p.media)
		return core.View{}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Audio: true, NowPlaying: true}))
	s, _ := demoflow.Lookup("letter")
	app.AudioDurations = map[string]time.Duration{"asset:" + s.Asset: time.Duration(s.Seconds) * time.Second}
	cmd := func(action, id, source string) {
		raw, _ := json.Marshal(command{Type: "provider", Token: "fixture", Provider: providerMessage{Request: 1, Action: action, Item: id, Provider: source}})
		app.Post(func() { p.receive(string(raw)) })
		app.Settle()
	}
	cmd("demo-play", "letter", "netease")
	if len(app.Players) != 0 {
		t.Fatal("VIP fixture played without a usable source")
	}
	cmd("demo-play", "letter", "bilibili")
	if len(app.Players) != 1 || !app.Players[0].Playing || app.Players[0].Source.URI != "asset:"+s.Asset {
		t.Fatal("fallback did not play authorized bundled fixture")
	}
	app.MediaCommand(core.MediaCommand{Kind: core.MediaSeek, Position: 36 * time.Second})
	app.Settle()
	cmd("demo-play", "letter", "youtube")
	if len(app.Players) != 1 || app.Players[0].Position != 36*time.Second || p.demoPick.Source != "youtube" {
		t.Fatal("same song source handoff restarted playback")
	}
	cmd("demo-stop", "", "")
	if p.demoState() != nil || !app.Players[0].Closed || app.NowPlaying() != nil {
		t.Fatal("sign out failed to clear active demo")
	}
}
