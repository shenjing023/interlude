package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/shenjing023/interlude/internal/state"
)

func TestNativeCommandKeyboardAndReturnPath(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	id1 := seedNeteaseTrack(t, app, m, "r:netease:401", "晚潮来信")
	id2 := seedNeteaseTrack(t, app, m, "r:netease:402", "海风")
	if len(app.Query("id:home-commands")) != 0 {
		t.Fatal("removed slash command entry should not appear on home")
	}
	app.Press("id:tab-search")
	app.Find("id:page-search")
	if len(app.Query("id:commands")) != 0 || len(app.Query("id:cmd-队列")) != 0 {
		t.Fatal("removed slash command UI should not appear in search")
	}
	runState(app, m, func() {
		m.query = "晚潮来信"
		m.filter = "netease"
		m.searchRows = []nativeTrack{m.remoteTrack[id1]}
		m.navTo("result")
	})
	app.Find("id:page-result")
	app.Press("id:track-" + id1)
	app.Find("id:native-player")
	app.Find("id:player-mode")
	app.Find("id:player-queue")
	app.Key("escape")
	app.Find("id:page-result")
	app.Find("id:track-" + id1)
	if m.query != "晚潮来信" || m.filter != "netease" {
		t.Fatalf("lost selection on back: %q %q", m.query, m.filter)
	}
	app.Key("escape")
	app.Find("id:page-search")
	app.Press("id:mini-open")
	app.Find("id:native-player")
	app.Press("id:player-play")
	if m.p.playing {
		t.Fatal("pause toggle failed")
	}
	runState(app, m, func() { m.queue = []string{id1, id2}; m.refresh() })
	id := m.current
	app.Key("ctrl+right")
	if id == m.current || m.p.playing {
		t.Fatal("next key failed or changed pause state")
	}
	app.Key("ctrl+left")
	if id != m.current || m.p.playing {
		t.Fatal("previous key failed")
	}
}

func TestNativeLikeOptimisticUndoAndRollback(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	id := "r:netease:501"
	runState(app, m, func() {
		m.remoteTrack[id] = nativeTrack{ID: id, Title: "晚潮来信", Source: "netease"}
		m.current = id
		m.queue = []string{id}
		m.refresh()
	})
	app.Press("id:mini-open")
	// Capture the first projection and the underlying bytes within the same
	// dispatch: this assertion is independent of device speed and timer jitter.
	var projected, early, stale bool
	runState(app, m, func() {
		m.favorite(id)
		t, _ := m.track(id)
		projected = t.Liked && m.player.GetUntracked().Track.Liked && slices.Contains(m.likeIDs(), id)
		early = slices.Contains(m.prefs.Likes, id)
		m.favorite(id)
		stale = m.pending != nil || m.player.GetUntracked().Track.Liked
	})
	if !projected || early || stale {
		t.Fatalf("invalid optimistic projection: %v %v %v", projected, early, stale)
	}
	app.Press("id:player-like")
	app.Find("id:undo")
	runState(app, m, func() { m.commitFavorite() })
	saved, e := state.Read(m.path)
	if e != nil || !bytes.Contains(saved.Prefs, []byte(id)) {
		t.Fatal("favorite not written")
	}
	app.Key("ctrl+z")
	if m.player.GetUntracked().Track.Liked || slices.Contains(m.prefs.Likes, id) {
		t.Fatal("Ctrl-Z did not restore heart")
	}
	saved, e = state.Read(m.path)
	if e != nil || bytes.Contains(saved.Prefs, []byte(id)) {
		t.Fatal("undone favorite still on disk")
	}
	old := m.path
	runState(app, m, func() { m.path = filepath.Join(os.DevNull, "not-writable") })
	app.Press("id:player-like")
	app.WaitFor("text:收藏未保存，已恢复原状态", 3*time.Second)
	if m.player.GetUntracked().Track.Liked || slices.Contains(m.prefs.Likes, id) || m.pending != nil || len(app.Query("id:undo")) != 0 {
		t.Fatal("failed edit escaped rollback")
	}
	runState(app, m, func() { m.path = old })
}

func TestNativeQueueNextUndoAndRecentMerge(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	t0 := seedNeteaseTrack(t, app, m, "r:netease:601", "第一首")
	t1 := seedNeteaseTrack(t, app, m, "r:netease:602", "第二首")
	t2 := seedNeteaseTrack(t, app, m, "r:netease:603", "晚潮来信")
	runState(app, m, func() { m.current = t0; m.queue = []string{t0, t1}; m.refresh() })
	original := slices.Clone(m.queue)
	current := m.current
	app.Press("id:mini-queue")
	app.Find("id:queue-sheet")
	if len(app.Query("id:drop-"+current)) > 0 {
		t.Fatal("current song can be dropped")
	}
	id := original[1]
	app.Press("id:drop-" + id)
	if slices.Contains(m.queue, id) || m.current != current {
		t.Fatal("wrong queue item removed")
	}
	app.Press("id:undo")
	if !slices.Equal(original, m.queue) {
		t.Fatal("queue order was not restored")
	}
	app.Press("id:queue-backdrop")
	runState(app, m, func() {
		m.tab("search")
		m.query = "晚潮来信"
		m.searchRows = []nativeTrack{m.remoteTrack[t2]}
		m.navTo("result")
	})
	app.Press("id:more-" + t2)
	app.Find("id:song-sheet")
	app.Press("id:row-play-next")
	if m.queue[1] != t2 || m.current != current || m.p.playing {
		t.Fatal("play next interrupted current song")
	}
	app.Press("id:mini-queue")
	app.Find("id:queue-sheet")
	app.Find("text:下一首 · 晚潮来信")
	app.Key("escape")
	if len(app.Query("id:queue-sheet")) != 0 {
		t.Fatal("escape did not close queue sheet")
	}
	app.Press("id:undo")
	if !slices.Equal(original, m.queue) {
		t.Fatal("queued next survived undo")
	}
	runState(app, m, func() { m.record(current); m.record(id); m.tab("home"); m.navTo("recent") })
	app.Press("id:clear-history")
	app.Find("id:recent-confirm-dialog")
	app.Press("id:recent-confirm")
	app.Find("id:empty-state")
	runState(app, m, func() { m.record(t2); m.refresh() })
	app.Press("id:undo")
	if !slices.Equal(m.prefs.Recent, []string{t2, id, current}) {
		t.Fatalf("undo clobbered fresh history: %v", m.prefs.Recent)
	}
}

func TestNativePlaylistUndoAndStorageFailure(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	id := seedNeteaseTrack(t, app, m, "r:netease:701", "晚潮来信")
	runState(app, m, func() {
		m.submit("create", "旅行", "")
		m.selected = id
		m.navTo("add")
	})
	app.Press("id:row-user:1")
	if !slices.Equal(m.prefs.Mixes[0].Songs, []string{id}) {
		t.Fatal("could not add to playlist")
	}
	app.Press("id:row-user:1")
	if len(m.prefs.Mixes[0].Songs) != 1 || !strings.Contains(m.notice, "已在") {
		t.Fatal("duplicate song or no feedback")
	}
	app.Press("id:undo")
	if len(m.prefs.Mixes[0].Songs) != 0 {
		t.Fatal("playlist undo failed")
	}
	old := m.path
	runState(app, m, func() { m.path = filepath.Join(os.DevNull, "not-writable") })
	app.Press("id:row-user:1")
	if len(m.prefs.Mixes[0].Songs) != 0 || !strings.Contains(m.notice, "无法写入") {
		t.Fatal("playlist falsely reported success")
	}
	runState(app, m, func() {
		m.path = old
		m.prefs.Recent = []string{strings.Repeat("x", state.MaxPrefs)}
		m.clearHistory()
		m.undo()
	})
	if len(m.prefs.Recent) > 0 || !m.screen.GetUntracked().CanUndo {
		t.Fatal("oversize preference payload accepted or no retry")
	}
}

func TestNativeSettingsAndCleanTabs(t *testing.T) {
	app, _ := nativeTestApp(t, 320, 568)
	app.Find("id:tab-home")
	app.Find("id:tab-search")
	app.Find("id:tab-settings")
	if len(app.Query("id:tab-local")) != 0 {
		t.Fatal("removed local tab should not appear")
	}
	app.Press("id:tab-settings")
	app.Find("id:row-login")
	app.Find("id:row-cache")
	if len(app.Query("id:row-connection")) != 0 || len(app.Query("id:row-plugins")) != 0 {
		t.Fatal("removed gateway settings should not appear")
	}
	if len(app.Query("id:mode-demo")) != 0 || len(app.Query("id:mode-live")) != 0 {
		t.Fatal("removed demo/live mode toggles should not appear in settings")
	}
	app.Press("id:row-login")
	app.Find("id:auth-start")
	if len(app.Query("id:demo-qr")) != 0 || len(app.Query("id:auth-scan")) != 0 || len(app.Query("id:auth-approve")) != 0 {
		t.Fatal("removed demo login controls should not appear")
	}
}

func TestNativeUndoMetadataWithoutNetworkCache(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	item := nativeTrack{ID: "r:netease:123", Title: "已收藏的离线条目", Source: "netease"}
	runState(app, m, func() {
		m.prefs.Likes = []string{item.ID}
		m.prefs.Saved = []nativeTrack{item}
		m.save()
		m.favorite(item.ID)
		m.commitFavorite()
	})
	if len(m.prefs.Saved) != 0 {
		t.Fatal("unlike did not remove saved metadata")
	}
	app.Press("id:undo")
	got, ok := m.track(item.ID)
	if !ok || !got.Liked || got.Title != item.Title || got.Playable {
		t.Fatalf("offline undo lost the cached metadata: %+v", got)
	}
	data, e := state.Read(m.path)
	if e != nil || !bytes.Contains(data.Prefs, []byte(item.Title)) {
		t.Fatal("restored metadata was not persisted")
	}
}
