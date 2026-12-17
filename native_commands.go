package main

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

// Commands use exactly the same handlers as touch. No command is ever passed
// to a search provider, even for an unknown name or a full-width slash.
func (a *nativeApp) shortcuts() {
	a.cx.OnKey("mod+k", a.showCommands)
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
	a.playErr = ""
	a.p.media(core.MediaCommand{Kind: core.MediaTogglePlayPause})
	if a.p.playing {
		a.record(a.current)
	}
	a.refresh()
}
func (a *nativeApp) showCommands() {
	a.prompt++
	a.problem = ""
	if a.route != "search" {
		a.navTo("search")
	} else {
		a.refresh()
	}
}
func (a *nativeApp) command(raw, filter string) bool {
	input := strings.TrimSpace(raw)
	if !strings.HasPrefix(input, "/") && !strings.HasPrefix(input, "／") {
		return false
	}
	words := strings.Fields(strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(input, "/"), "／")))
	a.problem = ""
	a.notice = ""
	if len(words) == 0 {
		a.showCommands()
		return true
	}
	if len(words) > 1 && words[0] != "播放" {
		a.fail("这条指令不用填写参数。输入 / 查看示例")
		return true
	}
	switch words[0] {
	case "播放":
		if len(words) == 1 {
			a.fail("在 /播放 后面加上歌名，例如 /播放 晚潮来信")
			return true
		}
		query := strings.Join(words[1:], " ")
		a.search(query, filter, false)
		if a.searchBusy || a.problem != "" {
			return true
		}
		// Ambiguous searches keep the result list instead of starting
		// whichever artist happened to be returned first.
		var matches []string
		for _, track := range a.searchRows {
			if strings.EqualFold(track.Title, query) {
				matches = append(matches, track.ID)
			}
		}
		if len(matches) == 1 {
			a.play(matches[0])
		} else if len(a.searchRows) > 0 {
			a.notice = "请从结果里选择要播放的版本"
			a.refresh()
		}
	case "正在播放":
		a.navTo("player")
	case "暂停", "继续":
		if (words[0] == "继续") != a.p.playing {
			a.toggle()
		}
		a.navTo("player")
	case "上一首", "下一首":
		k := core.MediaNext
		if words[0] == "上一首" {
			k = core.MediaPrevious
		}
		a.p.media(core.MediaCommand{Kind: k})
		a.navTo("player")
	case "喜欢", "取消喜欢":
		if t, ok := a.track(a.current); ok && t.Liked != (words[0] == "喜欢") {
			a.favorite(a.current)
		}
		a.navTo("player")
	case "队列":
		a.navTo("queue")
	case "歌词":
		a.navTo("lyrics")
	case "最近":
		a.navTo("recent")
	case "收藏":
		a.navTo("likes")
	case "导入":
		a.navTo("import")
	case "撤销":
		if a.message == nil || a.message.restore == nil {
			a.fail("暂时没有可以撤销的操作")
			return true
		}
		a.undo()
		if a.message == nil {
			a.notice = "已撤销上一步"
			a.refresh()
		}
	default:
		a.fail("没有这条指令。输入 / 查看可用操作")
	}
	return true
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
		case "local", "import":
			return "local"
		case "settings", "plugins", "connection", "login":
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
		// Chosen source -> acknowledgement -> player is one operation.
		// Collapse the temporary sheets and avoid nested player/queue loops.
		if a.route == "source" || a.route == "fallback" {
			if n := len(a.nav); n > 0 && a.nav[n-1].route == "source" {
				a.nav = a.nav[:n-1]
			}
		}
		if i := slices.IndexFunc(a.nav, func(f nativeLocation) bool { return f.route == "player" }); i >= 0 {
			a.nav = a.nav[:i]
			return
		}
		if a.route == "source" || a.route == "fallback" {
			return
		}
	}
	if len(a.nav) >= 32 {
		a.nav = slices.Delete(a.nav, 1, 2)
	}
	old := a.screen.GetUntracked()
	a.nav = append(a.nav, nativeLocation{route: a.route, selected: old.Selected, playlist: old.ListID})
}
