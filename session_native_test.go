package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPlaybackSessionSaveAndRestore(t *testing.T) {
	dir := t.TempDir()
	sessPath := filepath.Join(dir, "playback-session.json")

	app := &nativeApp{
		sessionPath: sessPath,
		p:           &controller{position: 83 * time.Second},
		current:     "r:netease:1",
		prefsState:  newPrefsState(),
		cacheState: cacheState{
			remoteTrack: map[string]nativeTrack{
				"r:netease:1": {ID: "r:netease:1", Title: "晴天", Artist: "周杰伦", Seconds: 269, Source: "netease", Playable: true},
				"r:netease:2": {ID: "r:netease:2", Title: "七里香", Artist: "周杰伦", Seconds: 299, Source: "netease", Playable: true},
			},
		},
		queueState: queueState{
			playCtxTitle:  "每日推荐",
			playCtxListID: "r:123456",
			playCtxIDs:    []string{"r:netease:1", "r:netease:2"},
		},
	}
	app.saveSession(true)

	restored := &nativeApp{
		sessionPath: sessPath,
		p:           &controller{},
		prefsState:  newPrefsState(),
		cacheState:  cacheState{remoteTrack: map[string]nativeTrack{}},
	}
	restored.restoreSession()

	if restored.current != "r:netease:1" {
		t.Fatalf("current = %q, want r:netease:1", restored.current)
	}
	if restored.playCtxTitle != "每日推荐" {
		t.Fatalf("playCtxTitle = %q, want 每日推荐", restored.playCtxTitle)
	}
	if restored.playCtxListID != "r:123456" {
		t.Fatalf("playCtxListID = %q, want r:123456", restored.playCtxListID)
	}
	if len(restored.playCtxIDs) != 2 || restored.playCtxIDs[1] != "r:netease:2" {
		t.Fatalf("playCtxIDs = %v, want [r:netease:1 r:netease:2]", restored.playCtxIDs)
	}
	if restored.p.position != 83*time.Second || restored.resumePos != 83*time.Second {
		t.Fatalf("restored position = %v (resumePos=%v), want 83s", restored.p.position, restored.resumePos)
	}
	if tr, ok := restored.rawTrack("r:netease:2"); !ok || tr.Title != "七里香" {
		t.Fatalf("restored track 2 = (%+v, %v), want 七里香", tr, ok)
	}
}

func TestPlaybackSessionNearEndResetsPosition(t *testing.T) {
	dir := t.TempDir()
	sessPath := filepath.Join(dir, "playback-session.json")

	err := writePlaybackSession(sessPath, playbackSession{
		CurrentID:   "r:netease:9",
		PositionSec: 197,
		Tracks:      []nativeTrack{{ID: "r:netease:9", Title: "夜曲", Seconds: 200, Source: "netease", Playable: true}},
	})
	if err != nil {
		t.Fatal(err)
	}

	restored := &nativeApp{
		sessionPath: sessPath,
		p:           &controller{},
		prefsState:  newPrefsState(),
		cacheState:  cacheState{remoteTrack: map[string]nativeTrack{}},
	}
	restored.restoreSession()

	if restored.current != "r:netease:9" {
		t.Fatalf("current = %q, want r:netease:9", restored.current)
	}
	if restored.p.position != 0 || restored.resumePos != 0 {
		t.Fatalf("expected near-end position to reset to 0, got %v / %v", restored.p.position, restored.resumePos)
	}
}

func TestPlaybackSessionLikesQueueSyncsWithLatestLikes(t *testing.T) {
	dir := t.TempDir()
	sessPath := filepath.Join(dir, "playback-session.json")

	err := writePlaybackSession(sessPath, playbackSession{
		CurrentID:   "r:netease:10",
		PositionSec: 42,
		Tracks:      []nativeTrack{{ID: "r:netease:10", Title: "旧歌", Seconds: 210, Source: "netease", Playable: true}},
	})
	if err != nil {
		t.Fatal(err)
	}

	restored := &nativeApp{
		sessionPath: sessPath,
		p:           &controller{},
		prefsState: prefsState{
			prefs: nativePrefs{
				Likes: []string{"r:netease:10", "r:netease:11"},
				Saved: []nativeTrack{
					{ID: "r:netease:10", Title: "最新歌名", Seconds: 210, Source: "netease", Playable: true},
					{ID: "r:netease:11", Title: "新收藏", Seconds: 180, Source: "netease", Playable: true},
				},
			},
			likedSet: map[string]struct{}{},
			savedMap: map[string]nativeTrack{},
		},
		cacheState: cacheState{remoteTrack: map[string]nativeTrack{}},
	}
	restored.rebuildPrefIndex()
	restored.restoreSession()

	if !restored.queueIsLikes() {
		t.Fatalf("expected likes queue, got playCtxIDs=%v", restored.playCtxIDs)
	}
	if tr, ok := restored.rawTrack("r:netease:10"); !ok || tr.Title != "最新歌名" {
		t.Fatalf("expected savedMap metadata to take precedence, got %+v", tr)
	}
}

func TestWindowQueueIDsCenteredOnCurrent(t *testing.T) {
	ids := make([]string, 300)
	for i := range ids {
		ids[i] = fmt.Sprintf("r:netease:%d", i)
	}
	win := windowQueueIDs(ids, "r:netease:150", 200)
	if len(win) != 200 {
		t.Fatalf("len(win) = %d, want 200", len(win))
	}
	if win[0] != "r:netease:50" || win[len(win)-1] != "r:netease:249" {
		t.Fatalf("window bounds = [%s .. %s], want [r:netease:50 .. r:netease:249]", win[0], win[len(win)-1])
	}
}

func TestPlaybackSessionCorruptFileIgnored(t *testing.T) {
	dir := t.TempDir()
	sessPath := filepath.Join(dir, "playback-session.json")
	if err := os.WriteFile(sessPath, []byte("{corrupt json"), 0600); err != nil {
		t.Fatal(err)
	}

	restored := &nativeApp{
		sessionPath: sessPath,
		p:           &controller{},
		prefsState:  newPrefsState(),
		cacheState:  cacheState{remoteTrack: map[string]nativeTrack{}},
	}
	restored.restoreSession()

	if restored.current != "" || len(restored.playCtxIDs) != 0 {
		t.Fatalf("expected corrupt file to be ignored cleanly, got current=%q queue=%v", restored.current, restored.playCtxIDs)
	}
}
