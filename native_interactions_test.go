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
	app.Key("ctrl+k")
	app.Find("id:page-search")
	app.Find("id:cmd-队列")
	app.Clear("id:search-input")
	app.Commit("id:search-input", "／播放 晚潮来信")
	app.Submit("id:search-input")
	app.Find("id:page-source")
	app.Press("id:row-bilibili")
	app.Press("id:row-player")
	app.Find("id:native-player")
	app.Press("id:player-back")
	app.Find("id:page-result")
	app.Find("id:track-d:letter")
	if m.query != "晚潮来信" || m.filter != "all" || m.currentSource != "bilibili" {
		t.Fatalf("lost selection on back: %q %q %q", m.query, m.filter, m.currentSource)
	}
	app.Key("escape")
	app.Find("id:page-search")
	app.Clear("id:search-input")
	app.Commit("id:search-input", "/不存在")
	epoch := m.searchEpoch
	app.Submit("id:search-input")
	if m.searchEpoch != epoch || !strings.Contains(m.problem, "指令") {
		t.Fatalf("unknown command entered search %d %s", m.searchEpoch, m.problem)
	}
	app.Clear("id:search-input")
	app.Commit("id:search-input", "/暂停")
	app.Submit("id:search-input")
	app.Find("id:native-player")
	if m.p.playing {
		t.Fatal("pause command failed")
	}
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
	app.Press("id:mini-open")
	id := m.current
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
	original := slices.Clone(m.queue)
	current := m.current
	app.Press("id:mini-queue")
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
	app.Press("id:tab-search")
	app.Press("id:example-晚潮来信")
	app.Press("id:more-d:letter")
	app.Press("id:row-play-next")
	if m.queue[1] != "d:letter" || m.current != current || m.p.playing {
		t.Fatal("play next interrupted current song")
	}
	app.Press("id:mini-queue")
	app.Find("text:下一首 · 晚潮来信")
	app.Press("id:undo")
	if !slices.Equal(original, m.queue) {
		t.Fatal("queued next survived undo")
	}
	runState(app, m, func() { m.record(current); m.record(id); m.tab("home"); m.navTo("recent") })
	app.Press("id:clear-history")
	app.Find("id:empty-state")
	runState(app, m, func() { m.record("d:letter"); m.refresh() })
	app.Press("id:undo")
	if !slices.Equal(m.prefs.Recent, []string{"d:letter", id, current}) {
		t.Fatalf("undo clobbered fresh history: %v", m.prefs.Recent)
	}
}

func TestNativePlaylistUndoAndStorageFailure(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	runState(app, m, func() {
		m.submit("create", "旅行", "")
		m.tab("search")
		m.action("song", "d:letter")
		m.navTo("add")
	})
	app.Press("id:row-user:1")
	if !slices.Equal(m.prefs.Mixes[0].Songs, []string{"d:letter"}) {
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

func TestNativeOfflineSearchAndDisclosure(t *testing.T) {
	app, m := nativeTestApp(t, 320, 568)
	app.Press("id:tab-settings")
	if len(app.Query("id:row-connection")) != 0 {
		t.Fatal("advanced connection shown in demo")
	}
	app.Press("id:row-login")
	app.Press("id:auth-start")
	if len(app.Query("id:auth-start")) != 0 || len(app.Query("id:auth-approve")) != 0 {
		t.Fatal("wrong step exposed")
	}
	app.Press("id:auth-scan")
	app.Find("id:auth-approve")
	if len(app.Query("id:auth-scan")) != 0 || len(app.Query("id:demo-qr")) != 0 {
		t.Fatal("obsolete step visible")
	}
	runState(app, m, func() { m.demoExpires = time.Now().Add(-time.Second) })
	app.Press("id:auth-approve")
	app.Find("text:授权码已过期，请重新获取。")
	app.Find("id:auth-start")
	app.Press("id:tab-settings")
	app.Press("id:mode-live")
	app.Find("id:row-connection")
	app.Press("id:row-login")
	app.Find("id:login-connect")
	if len(app.Query("id:auth-start")) != 0 {
		t.Fatal("offered unusable login")
	}
	audioFile, _ := filepath.Abs("resources/audio/sun-00.mp3")
	var id string
	var err error
	runState(app, m, func() { s, e := m.local.Import(audioFile, "本地夜曲.mp3", false); id = "l:" + s.ID; err = e })
	if err != nil {
		t.Fatal(err)
	}
	app.Press("id:tab-search")
	app.Clear("id:search-input")
	app.Commit("id:search-input", "夜曲")
	app.Submit("id:search-input")
	app.Find("id:track-" + id)
	app.Press("id:show-sources")
	app.Press("id:filter-local")
	app.Find("id:track-" + id)
	if m.problem != "" || m.filter != "local" || m.searchBusy {
		t.Fatal("local search required account")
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
