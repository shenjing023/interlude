package main

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

func (a *nativeApp) shortcuts() {
	a.cx.OnKey("mod+k", func() { a.tab("search") })
	a.cx.OnKey("escape", func() { a.back() })
	a.cx.OnKey("space", a.toggle)
	for key, fn := range map[string]func(){
		"mod+z":     a.undo,
		"mod+right": func() { a.p.media(core.MediaCommand{Kind: core.MediaNext}) },
		"mod+left":  func() { a.p.media(core.MediaCommand{Kind: core.MediaPrevious}) },
	} {
		a.cx.OnKeyWith(key, core.KeyOptions{When: core.KeyNotEditing}, fn)
	}
}

func (a *nativeApp) toggle() {
	if a.loadingPlay {
		a.playArb.Invalidate()
		a.loadingPlay = false
		a.notice = ""
		a.p.set(false)
		a.updatePlayer("")
		a.refresh()
		return
	}
	if (a.playErr != "" || (!a.p.playing && a.p.nativeItem == nil)) && a.current != "" && a.sourceFor(a.current) != "" {
		a.playErr = ""
		a.retriedTrackID = ""
		delete(a.remoteURL, a.current)
		a.playRemoteTrack(a.current, false, 0)
		return
	}
	a.playErr = ""
	a.p.media(core.MediaCommand{Kind: core.MediaTogglePlayPause})
	a.refresh()
}

func (a *nativeApp) primaryTab() string {
	for i := len(a.nav); i >= 0; i-- {
		name := a.route
		if i < len(a.nav) {
			name = a.nav[i].route
		}
		switch name {
		case "result", "empty", "search":
			return "search"
		case "settings", "login":
			return "settings"
		case "home":
			return "home"
		}
	}
	return "home"
}

// Retain exactly the parent screen's own selection, not the track chosen in
// its child. Search results stay available when returning from the player.
type nativeLocation struct {
	route, selected, playlist string
}

func (a *nativeApp) push(route string) {
	if route == "home" {
		a.nav = nil
		return
	}
	if route == "player" {
		if i := slices.IndexFunc(a.nav, func(f nativeLocation) bool { return f.route == "player" }); i >= 0 {
			a.nav = a.nav[:i]
			return
		}
	}
	if len(a.nav) >= 32 {
		a.nav = slices.Delete(a.nav, 1, 2)
	}
	old := a.screen.GetUntracked()
	a.nav = append(a.nav, nativeLocation{route: a.route, selected: old.Selected, playlist: old.ListID})
}
