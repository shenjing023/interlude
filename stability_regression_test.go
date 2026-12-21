package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestP1FastSwitchUncachedThenCachedKeepsLatest(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	idB := seedNeteaseTrack(t, app, m, "r:netease:2002", "已缓存曲目 B")

	// Register uncached track A metadata without caching its audio.
	idA := "r:netease:1001"
	var epochA uint64
	var ctxACanceled bool

	runState(app, m, func() {
		m.remoteTrack[idA] = nativeTrack{
			ID:       idA,
			Title:    "未缓存曲目 A",
			Artist:   "测试歌手",
			Source:   "netease",
			Seconds:  180,
			Playable: true,
		}
		// Simulate uncached A starting an async play resolution.
		snap, _ := m.accountSnapshot()
		var ctxA interface{ Err() error }
		epochA, ctxA = m.playArb.Begin(snap.Ctx)
		m.loadingPlay = true

		// User immediately taps cached track B before A finishes.
		m.playRemoteTrack(idB, true, 0)
		ctxACanceled = ctxA.Err() != nil
	})

	if !ctxACanceled {
		t.Fatal("expected in-flight resolve context for track A to be cancelled when cached B is tapped")
	}
	if m.playArb.IsCurrent(epochA) {
		t.Fatal("stale track A epoch must not remain current after cached B starts playing")
	}
	if m.current != idB || !m.p.playing {
		t.Fatalf("expected cached track B playing, got current=%q playing=%v", m.current, m.p.playing)
	}
	if np := app.NowPlaying(); np.Title != "已缓存曲目 B" {
		t.Fatalf("expected NowPlaying title to remain B, got %q", np.Title)
	}
	if m.loadingPlay {
		t.Fatal("expected loadingPlay to be cleared once cached track B starts")
	}
}

func TestP1CorruptedPrefsPreservedByteForByte(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	dir := t.TempDir()

	// 1. Corrupted existing config must be preserved byte-for-byte and never overwritten.
	corruptPath := filepath.Join(dir, "native-interlude.json")
	rawCorrupt := []byte(`{"preferences": {broken json`)
	if err := os.WriteFile(corruptPath, rawCorrupt, 0o600); err != nil {
		t.Fatal(err)
	}
	runState(app, m, func() {
		m.path = corruptPath
		m.prefsProtected = false
		m.problem = ""
		existed, err := m.loadPrefs(corruptPath)
		if !existed || err == nil {
			t.Fatalf("expected corrupted config to report existed=true and error, got existed=%v err=%v", existed, err)
		}
		if !m.prefsProtected {
			t.Fatal("expected prefsProtected to be enabled on corrupted config")
		}
		if m.save() {
			t.Fatal("save() must refuse to overwrite a protected corrupted config file")
		}
	})
	gotBytes, err := os.ReadFile(corruptPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotBytes, rawCorrupt) {
		t.Fatalf("corrupted config file was altered: got %q, want %q", gotBytes, rawCorrupt)
	}

	// 2. First install (file does not exist) initializes and saves normally.
	freshPath := filepath.Join(dir, "fresh-interlude.json")
	runState(app, m, func() {
		m.path = freshPath
		m.prefsProtected = false
		m.problem = ""
		existed, err := m.loadPrefs(freshPath)
		if existed || err != nil {
			t.Fatalf("expected fresh install existed=false err=nil, got existed=%v err=%v", existed, err)
		}
		if m.prefsProtected {
			t.Fatal("fresh install must not set prefsProtected")
		}
		if !m.save() {
			t.Fatal("fresh install save() should succeed")
		}
	})
	if _, err := os.Stat(freshPath); err != nil {
		t.Fatalf("expected fresh install to create config file: %v", err)
	}
}

func TestP1AccountSwitchIsolatesStalePrefetch(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)

	runState(app, m, func() {
		// Account 1 active.
		sess1 := m.currentSession()
		sess1.UserID = 1001
		sess1.MusicU = "account1-token"
		m.resetAccountScope(sess1)
		m.authStatus = "connected"

		snap1, _ := m.accountSnapshot()
		m.prefetchInFlight["r:netease:9001"] = true

		// Switch to Account 2.
		sess2 := sess1
		sess2.UserID = 2002
		sess2.MusicU = "account2-token"
		m.resetAccountScope(sess2)

		if snap1.Ctx.Err() == nil {
			t.Fatal("expected account 1 context to be cancelled on account switch")
		}
		if m.account.Matches(snap1) {
			t.Fatal("account 1 snapshot must not match after switching to account 2")
		}
		if len(m.prefetchInFlight) != 0 {
			t.Fatalf("expected prefetchInFlight to be cleared on account switch, got %v", m.prefetchInFlight)
		}

		// Simulate stale Account 1 prefetch callback attempting to write back.
		if m.account.Matches(snap1) {
			m.remoteURL["r:netease:9001"] = cachedNeteaseStream{url: "https://stale.invalid/9001.mp3"}
		}
		if _, leaked := m.remoteURL["r:netease:9001"]; leaked {
			t.Fatal("stale account 1 prefetch result leaked into account 2 state")
		}
	})
}

func TestP2AccountPagesDoNotBlockEachOther(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)

	runState(app, m, func() {
		// Even while authBusy is true (e.g. login verification in progress),
		// per-page content requests are tracked independently.
		m.authBusy = true
		kMy, snapMy, okMy := m.account.BeginRequest("netease-my", "")
		if !okMy {
			t.Fatal("expected netease-my to begin")
		}
		kDaily, snapDaily, okDaily := m.account.BeginRequest("netease-daily", "")
		if !okDaily {
			t.Fatal("expected netease-daily to begin while netease-my is in flight")
		}
		m.route = "daily"
		m.refresh()
		if !m.screen.Get().Busy {
			t.Fatal("expected daily screen to report Busy while netease-daily is in flight")
		}
		m.account.EndRequest(snapDaily, kDaily)
		m.refresh()
		if m.screen.Get().Busy {
			t.Fatal("expected daily screen Busy to clear once netease-daily completes")
		}
		if !m.account.IsRequestBusy("netease-my", "") {
			t.Fatal("expected netease-my to remain in flight independently")
		}
		m.account.EndRequest(snapMy, kMy)
	})
}

func TestPlaylistPaginationOver200Tracks(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)

	const listID = "r:netease-pl-likes"
	allIDs := make([]int64, 250)
	firstPage := make([]string, 0, 200)
	for i := 0; i < 250; i++ {
		allIDs[i] = int64(500000 + i)
	}

	runState(app, m, func() {
		for i := 0; i < 200; i++ {
			tid := fmt.Sprintf("r:netease:%d", allIDs[i])
			m.remoteTrack[tid] = nativeTrack{
				ID:       tid,
				Title:    fmt.Sprintf("红心曲目 %03d", i+1),
				Artist:   "测试歌手",
				Source:   "netease",
				Playable: true,
			}
			firstPage = append(firstPage, tid)
		}
		m.remoteMix[listID] = nativeCollection{
			ID:          listID,
			Name:        "我喜欢的音乐",
			SpecialType: 5,
			TrackCount:  250,
			TrackIDs:    allIDs,
			Songs:       firstPage,
		}
		m.playlist = listID
		m.navTo("list")
	})

	sc := m.screen.Get()
	if !sc.HasMore || sc.LoadedCount != 200 || sc.TotalCount != 250 {
		t.Fatalf("expected pagination state HasMore=true Loaded=200 Total=250, got HasMore=%v Loaded=%d Total=%d", sc.HasMore, sc.LoadedCount, sc.TotalCount)
	}
	app.Find("id:playlist-count")
	if len(app.Query("id:list-load-more")) != 0 {
		t.Fatal("expected no top load-more button before scrolling or error")
	}

	// Error state propagates to LoadMoreErr while keeping pagination retryable.
	runState(app, m, func() {
		col := m.remoteMix[listID]
		col.PageErr = "加载更多失败：网络超时"
		m.remoteMix[listID] = col
		m.refresh()
	})
	if got := m.screen.Get().LoadMoreErr; got != "加载更多失败：网络超时" {
		t.Fatalf("expected LoadMoreErr to propagate, got %q", got)
	}

	// Loading remaining 50 tracks completes pagination and hides footer.
	runState(app, m, func() {
		col := m.remoteMix[listID]
		for i := 200; i < 250; i++ {
			tid := fmt.Sprintf("r:netease:%d", allIDs[i])
			m.remoteTrack[tid] = nativeTrack{
				ID:       tid,
				Title:    fmt.Sprintf("红心曲目 %03d", i+1),
				Artist:   "测试歌手",
				Source:   "netease",
				Playable: true,
			}
			col.Songs = append(col.Songs, tid)
		}
		col.PageErr = ""
		m.remoteMix[listID] = col
		m.refresh()
	})
	sc = m.screen.Get()
	if sc.HasMore || sc.LoadedCount != 250 || sc.TotalCount != 250 {
		t.Fatalf("expected completed pagination HasMore=false Loaded=250 Total=250, got HasMore=%v Loaded=%d Total=%d", sc.HasMore, sc.LoadedCount, sc.TotalCount)
	}
	if len(app.Query("id:list-pagination")) != 0 {
		t.Fatal("expected list-pagination footer to hide once all tracks are loaded")
	}
}

func TestPlaylistPlaybackAutoPrefetchesNearEnd(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)

	const listID = "r:netease-pl-prefetch"
	allIDs := make([]int64, 250)
	firstPage := make([]string, 0, 200)
	for i := 0; i < 250; i++ {
		allIDs[i] = int64(600000 + i)
	}

	runState(app, m, func() {
		for i := 0; i < 200; i++ {
			tid := fmt.Sprintf("r:netease:%d", allIDs[i])
			m.remoteTrack[tid] = nativeTrack{
				ID:       tid,
				Title:    fmt.Sprintf("歌单曲目 %03d", i+1),
				Artist:   "测试歌手",
				Source:   "netease",
				Playable: true,
			}
			firstPage = append(firstPage, tid)
		}
		col := nativeCollection{
			ID:         listID,
			Name:       "长歌单测试",
			TrackCount: 250,
			TrackIDs:   allIDs,
			Songs:      firstPage,
		}
		m.remoteMix[listID] = col
		m.setPlaylistPlayContext(col)

		// Playing early in the loaded queue should not trigger a prefetch.
		m.maybePrefetchPlaylistForPlayback(firstPage[10])
		if m.account.IsRequestBusy("netease-playlist-more", "netease-pl-prefetch") {
			t.Fatal("did not expect prefetch when playing track 11 of 200")
		}

		// Playing within the last 10 loaded tracks should trigger background pagination.
		m.maybePrefetchPlaylistForPlayback(firstPage[195])
		if !m.account.IsRequestBusy("netease-playlist-more", "netease-pl-prefetch") {
			t.Fatal("expected prefetch to trigger when playing near the end of loaded playlist")
		}
		// Cancel the in-flight request context immediately so tests do not hit the network.
		m.account.Reset(m.ctx, 0)
	})
}

func TestProtectedPrefsRecoveryCreatesBackupAndUnlocksWrites(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "native-interlude.json")
	corrupt := []byte("{\"prefs\": {corrupted json")
	if err := os.WriteFile(cfgPath, corrupt, 0o600); err != nil {
		t.Fatal(err)
	}

	runState(app, m, func() {
		m.path = cfgPath
		m.prefsProtected = false
		_, err := m.loadPrefs(cfgPath)
		if err == nil {
			t.Fatal("expected loadPrefs error on corrupt config")
		}
		if !m.prefsProtected {
			t.Fatal("expected prefsProtected=true")
		}
		m.navTo("settings")
	})
	app.Find("id:row-prefs-recover")

	runState(app, m, func() {
		m.action("prefs-recover", "")
	})
	if m.prefsProtected {
		t.Fatal("expected prefsProtected=false after recovery")
	}
	if len(app.Query("id:row-prefs-recover")) != 0 {
		t.Fatal("expected prefs-recover row to hide after recovery")
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	foundBackup := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "native-interlude.json.corrupt-") && strings.HasSuffix(e.Name(), ".bak") {
			got, readErr := os.ReadFile(filepath.Join(dir, e.Name()))
			if readErr != nil {
				t.Fatal(readErr)
			}
			if !bytes.Equal(got, corrupt) {
				t.Fatalf("backup bytes mismatch: got %q want %q", got, corrupt)
			}
			foundBackup = true
		}
	}
	if !foundBackup {
		t.Fatal("expected corrupt config backup file to exist")
	}

	runState(app, m, func() {
		m.prefs.LeftHand = true
		if !m.save() {
			t.Fatal("expected save to succeed after recovery")
		}
	})
}

func TestCancelStaleCacheDownloadsStopsInactiveTrack(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)

	ctxA, cancelA := context.WithCancel(context.Background())
	ctxB, cancelB := context.WithCancel(context.Background())
	defer cancelA()
	defer cancelB()

	runState(app, m, func() {
		m.cacheTasks["r:netease:1"] = activeCacheTask{cancel: cancelA, seq: 1}
		m.cacheTasks["r:netease:2"] = activeCacheTask{cancel: cancelB, seq: 2}
		m.cacheTimers["r:netease:1"] = time.AfterFunc(time.Minute, func() {})

		m.cancelStaleCacheDownloads("r:netease:2", "r:netease:3")

		if ctxA.Err() == nil {
			t.Fatal("expected inactive track A cache download context to be canceled")
		}
		if ctxB.Err() != nil {
			t.Fatal("expected active track B cache download context to remain active")
		}
		if _, exists := m.cacheTimers["r:netease:1"]; exists {
			t.Fatal("expected inactive track A cache timer to be removed")
		}
		if _, exists := m.cacheTasks["r:netease:1"]; exists {
			t.Fatal("expected inactive track A cache task to be removed")
		}
		m.cancelAllCacheDownloads()
	})
}

func TestPruneRemoteCachesEvictsOldMixDetailsAndTracks(t *testing.T) {
	app, m := nativeTestApp(t, 390, 844)

	runState(app, m, func() {
		var cloudIDs []string
		for i := 0; i < 25; i++ {
			mixID := fmt.Sprintf("r:pl-%02d", i)
			songs := make([]string, 0, 30)
			trackIDs := make([]int64, 0, 30)
			for j := 0; j < 30; j++ {
				rawID := int64(i*100 + j + 1)
				tid := fmt.Sprintf("r:netease:%d", rawID)
				m.remoteTrack[tid] = nativeTrack{ID: tid, Title: fmt.Sprintf("T-%d", rawID), Source: "netease", Playable: true}
				songs = append(songs, tid)
				trackIDs = append(trackIDs, rawID)
			}
			m.remoteMix[mixID] = nativeCollection{
				ID:         mixID,
				Name:       fmt.Sprintf("歌单 %02d", i),
				TrackCount: len(songs),
				TrackIDs:   trackIDs,
				Songs:      songs,
			}
			m.touchRemoteMix(mixID)
			if i < 3 {
				cloudIDs = append(cloudIDs, mixID)
			}
		}
		m.remotePages["cloud"] = cloudIDs
		m.playlist = "r:pl-24"
		m.playCtxListID = "r:pl-23"
		m.playCtxIDs = append([]string(nil), m.remoteMix["r:pl-23"].Songs...)

		m.pruneRemoteCaches()

		if len(m.remoteMix["r:pl-24"].Songs) != 30 || len(m.remoteMix["r:pl-23"].Songs) != 30 {
			t.Fatal("expected active viewing and playing playlists to remain intact")
		}
		// Old cloud-listed mix #0 should retain metadata but have its Songs/TrackIDs cleared.
		if mix0, ok := m.remoteMix["r:pl-00"]; !ok || mix0.Name == "" || len(mix0.Songs) != 0 || len(mix0.TrackIDs) != 0 {
			t.Fatalf("expected old listed mix details to be cleared, got %+v", mix0)
		}
		// Old unlisted mix #4 (5th oldest out of 25) should be evicted from remoteMix.
		if _, exists := m.remoteMix["r:pl-04"]; exists {
			t.Fatal("expected old unlisted mix r:pl-04 to be evicted")
		}
		if len(m.remoteTrack) > 120 {
			t.Fatalf("expected remoteTrack to be pruned down, got %d", len(m.remoteTrack))
		}
	})
}
