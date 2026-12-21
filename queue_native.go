package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

const playlistPlaybackPrefetchRemaining = 10

type queueState struct {
	playCtxTitle    string
	playCtxListID   string
	playCtxIDs      []string
	playErr         string
	retriedTrackID  string
	loadingPlay     bool
	wasPlaying      bool
	resumeTrackID   string
	resumePos       time.Duration
	lastSessionSave time.Time
	lastSavedTrack  string
	lastSavedPosSec float64
}

func (a *nativeApp) asset(id, provider string) (uri, ext string, headers map[string]string, ok bool) {
	if provider == "" || a.sourceFor(id) != provider {
		return "", "", nil, false
	}
	if a.cache != nil {
		if p, ok := a.cache.Path(id); ok {
			return p, "", nil, true
		}
	}
	st, ok := a.remoteURL[id]
	if !ok || st.url == "" || !time.Now().Before(st.expires) {
		return "", "", nil, false
	}
	return st.url, st.ext, st.headers, true
}

func (a *nativeApp) assign(id, source string, play, record bool) bool {
	t, ok := a.track(id)
	if !ok {
		return false
	}
	uri, ext, headers, ok := a.asset(id, source)
	if !ok {
		return false
	}
	if id != a.current {
		a.retriedTrackID = ""
	}
	if id != a.current || a.p.nativeItem == nil || a.p.nativeItem.uri != uri {
		startPos := time.Duration(0)
		if id == a.resumeTrackID && a.resumePos > 0 {
			startPos = a.resumePos
		}
		a.resumeTrackID = ""
		a.resumePos = 0
		a.p.closePlayer()
		a.p.position = startPos
		a.p.nativeItem = &playbackItem{uri: uri, title: t.Title, artist: t.Artist, album: "间奏", ext: ext, headers: headers, duration: time.Duration(t.Seconds) * time.Second}
	}
	a.playErr = ""
	a.current = id
	a.p.set(play)
	a.p.publish()
	a.updatePlayer("")
	a.saveSession(true)
	return true
}

func (a *nativeApp) updatePlayer(problem string) {
	if problem != "" {
		if a.current != "" && a.sourceFor(a.current) != "" && a.retriedTrackID != a.current {
			if a.p.nativeItem == nil || strings.HasPrefix(a.p.nativeItem.uri, "http") {
				a.retriedTrackID = a.current
				delete(a.remoteURL, a.current)
				a.playRemoteTrack(a.current, false, 0)
				return
			}
		}
		a.playErr = "无法播放这首音频"
	} else if a.p.playing && a.p.position > 0 && a.retriedTrackID == a.current {
		a.retriedTrackID = ""
	}
	t, _ := a.track(a.current)
	if q := a.remoteURL[a.current].quality; q != "" && !strings.Contains(t.Note, q) {
		if t.Note != "" {
			t.Note = t.Note + " · " + q
		} else {
			t.Note = q
		}
	}
	var lyrics []nativeLyric
	if strings.HasPrefix(a.current, "r:netease:") {
		lyrics = a.remoteLyrics[a.current]
	}
	loading := a.loadingPlay || (a.p.playing && a.p.buffering)
	dur := a.p.activeDuration().Seconds()
	if dur <= 0 && t.Seconds > 0 {
		dur = float64(t.Seconds)
	}
	a.player.Set(&nativePlayback{Track: t, Position: a.p.position.Seconds(), Duration: dur, Playing: a.p.playing, Loading: loading, LyricsLoading: a.lyricsLoading[a.current], PlayMode: a.playMode(), Lyrics: lyrics, Problem: a.playErr})
	if a.wasPlaying && !a.p.playing {
		a.saveSession(true)
	} else if a.p.playing && a.current != "" {
		a.saveSession(false)
	}
	a.wasPlaying = a.p.playing
}

func (a *nativeApp) playMode() string {
	switch a.prefs.PlayMode {
	case "single", "shuffle":
		return a.prefs.PlayMode
	default:
		return "loop"
	}
}

func (a *nativeApp) cyclePlayMode() {
	switch a.playMode() {
	case "loop":
		a.prefs.PlayMode = "single"
	case "single":
		a.prefs.PlayMode = "shuffle"
	default:
		a.prefs.PlayMode = "loop"
	}
	a.save()
	a.updatePlayer("")
	a.refresh()
}

func (a *nativeApp) queueIDs() []string {
	if len(a.playCtxIDs) > 0 {
		return a.playCtxIDs
	}
	return a.likeIDs()
}

func (a *nativeApp) queueTitle() string {
	if len(a.playCtxIDs) > 0 && a.playCtxTitle != "" {
		return a.playCtxTitle
	}
	return "我喜欢的音乐"
}

func (a *nativeApp) queueIsLikes() bool {
	return len(a.playCtxIDs) == 0
}

func (a *nativeApp) isHeartbeatQueue() bool {
	return len(a.playCtxIDs) > 0 && a.playCtxTitle == "心动模式"
}

func (a *nativeApp) clearPlayContext() {
	a.playCtxTitle = ""
	a.playCtxListID = ""
	a.playCtxIDs = nil
	a.saveSession(true)
}

func (a *nativeApp) setPlayContext(title string, ids []string) {
	a.playCtxTitle = strings.TrimSpace(title)
	a.playCtxListID = ""
	a.playCtxIDs = slices.Clone(ids)
	a.saveSession(true)
}

func (a *nativeApp) setPlaylistPlayContext(m nativeCollection) {
	a.playCtxTitle = strings.TrimSpace(m.Name)
	a.playCtxListID = m.ID
	a.playCtxIDs = slices.Clone(m.Songs)
	a.saveSession(true)
}

func (a *nativeApp) maybePrefetchPlaylistForPlayback(trackID string) {
	if a.playCtxListID == "" || !strings.HasPrefix(a.playCtxListID, "r:") || len(a.playCtxIDs) == 0 {
		return
	}
	idx := slices.Index(a.playCtxIDs, trackID)
	if idx < 0 || len(a.playCtxIDs)-1-idx > playlistPlaybackPrefetchRemaining {
		return
	}
	rawID := strings.TrimPrefix(a.playCtxListID, "r:")
	m, ok := a.remoteMix[a.playCtxListID]
	if !ok || len(m.TrackIDs) == 0 {
		if a.ncm != nil {
			a.fetchNeteaseAccount("netease-playlist", rawID)
		}
		return
	}
	if len(m.TrackIDs) <= len(m.Songs) || m.PageErr != "" {
		return
	}
	a.fetchNeteasePlaylistMore(rawID)
}

func (a *nativeApp) canPlay(id string) bool {
	if a.sourceFor(id) == "" {
		return false
	}
	if a.pinnedFallback(id) != "" {
		return true
	}
	if t, ok := a.track(id); ok && !t.Playable {
		return false
	}
	return true
}

func (a *nativeApp) advance(dir int, play, ended bool) {
	if ended && a.playMode() == "single" {
		a.p.rewindSelected(play, true)
		a.updatePlayer("")
		return
	}
	queue := a.queueIDs()
	if len(queue) == 0 {
		a.p.set(false)
		a.updatePlayer("")
		return
	}
	if a.playMode() == "shuffle" {
		candidates := make([]string, 0, len(queue))
		for _, id := range queue {
			if (id != a.current || len(queue) == 1) && a.canPlay(id) {
				candidates = append(candidates, id)
			}
		}
		if len(candidates) > 0 {
			id := candidates[rand.IntN(len(candidates))]
			if id == a.current {
				a.p.rewindSelected(play, ended)
				a.updatePlayer("")
				return
			}
			a.maybePrefetchPlaylistForPlayback(id)
			src := a.sourceFor(id)
			if a.assign(id, src, play, true) {
				a.playArb.Invalidate()
				a.cancelStaleCacheDownloads(id, a.nextQueueTrackID())
				a.loadingPlay = false
				a.notice = ""
				a.ensureLyricsFor(id)
				a.refresh()
				return
			}
			a.playRemoteTrack(id, false, dir)
			return
		}
	}
	at := slices.Index(queue, a.current)
	for n := 0; n < len(queue); n++ {
		at = nextIndex(at, dir, len(queue))
		id := queue[at]
		if id == a.current {
			a.p.rewindSelected(play, ended)
			a.updatePlayer("")
			return
		}
		if !a.canPlay(id) {
			continue
		}
		a.maybePrefetchPlaylistForPlayback(id)
		src := a.sourceFor(id)
		if a.assign(id, src, play, true) {
			a.playArb.Invalidate()
			a.cancelStaleCacheDownloads(id, a.nextQueueTrackID())
			a.loadingPlay = false
			a.notice = ""
			a.ensureLyricsFor(id)
			a.refresh()
			return
		}
		a.playRemoteTrack(id, false, dir)
		return
	}
	a.p.set(false)
	a.updatePlayer("")
}

func (a *nativeApp) play(id string) {
	t, ok := a.track(id)
	if !ok {
		return
	}
	if !t.Playable && a.pinnedFallback(id) == "" {
		a.inform("该曲目暂无网易云版权，可在「更多」中切换替代音源", nil, nil)
		return
	}
	switch a.route {
	case "daily":
		a.setPlayContext("每日推荐", a.remotePages["daily"])
	case "list":
		if m, ok := a.collection(a.playlist); ok && len(m.Songs) > 0 {
			a.setPlaylistPlayContext(m)
		}
	case "likes", "search", "result":
		a.clearPlayContext()
	}
	if id != a.current {
		a.resumeTrackID = ""
		a.resumePos = 0
	}
	a.selected = id
	a.maybePrefetchPlaylistForPlayback(id)
	if a.sourceFor(id) != "" {
		a.playRemoteTrack(id, true, 0)
		return
	}
	a.fail("暂不支持播放该曲目")
}

func (a *nativeApp) seek(f float64) {
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
		return
	}
	dur := a.p.activeDuration()
	if dur <= 0 && a.current != "" {
		if t, ok := a.track(a.current); ok && t.Seconds > 0 {
			dur = time.Duration(t.Seconds) * time.Second
		}
	}
	if dur <= 0 {
		return
	}
	pos := time.Duration(f * float64(dur))
	if a.p.nativeItem == nil && a.current != "" {
		a.p.position = pos
		a.resumeTrackID = a.current
		a.resumePos = pos
		a.updatePlayer("")
		a.saveSession(true)
		return
	}
	a.p.media(core.MediaCommand{Kind: core.MediaSeek, Position: pos})
	a.saveSession(true)
}
