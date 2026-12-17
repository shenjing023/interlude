package main

import (
	"slices"
	"strings"
	"time"

	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/localmedia"
)

// Transient UI operations live on the NSGo scope. Timers only enqueue work;
// identity checks keep expired callbacks from settling a newer interaction.
const undoWindow = 8 * time.Second
const likeDelay = 120 * time.Millisecond

type feedback struct {
	text    string
	restore func() bool
	expire  func()
	timer   *time.Timer
}
type pendingFavorite struct {
	id    string
	liked bool
	timer *time.Timer
}

func (a *nativeApp) settleMessage() {
	f := a.message
	if f == nil {
		return
	}
	a.message = nil
	f.timer.Stop()
	if f.expire != nil {
		f.expire()
	}
}
func (a *nativeApp) inform(text string, restore func() bool, expire func()) {
	a.settleMessage()
	f := &feedback{text: text, restore: restore, expire: expire}
	a.message = f
	f.timer = time.AfterFunc(undoWindow, func() {
		a.cx.Post(func() {
			if a.message == f {
				a.settleMessage()
				a.refresh()
			}
		})
	})
	a.refresh()
}
func (a *nativeApp) undo() {
	f := a.message
	if f == nil || f.restore == nil {
		return
	}
	f.timer.Stop()
	a.message = nil
	a.problem = ""
	if !f.restore() {
		a.inform("恢复失败，请再试一次", f.restore, f.expire)
		return
	}
	a.updatePlayer("")
	a.refresh()
}
func (a *nativeApp) closeEdits() {
	a.commitFavorite()
	a.settleMessage()
}
func (a *nativeApp) displayTrack(t nativeTrack) nativeTrack {
	if p := a.pending; p != nil && p.id == t.ID {
		t.Liked = p.liked
	}
	return t
}

// Show the new heart in every view before touching disk. A second tap during
// the debounce window cancels both edits. No unrelated preference write can
// persist a half-completed edit because the optimistic value is an overlay.
func (a *nativeApp) favorite(id string) {
	if p := a.pending; p != nil {
		if p.id == id {
			a.undo()
			return
		}
		if !a.commitFavorite() {
			return
		}
	}
	t, ok := a.track(id)
	if !ok {
		return
	}
	if strings.HasPrefix(id, "l:") && (a.importing || a.local.ReadOnly()) {
		a.inform("曲库暂时不可修改，请稍后再试", nil, nil)
		return
	}
	if !t.Liked && !strings.HasPrefix(id, "l:") && (len(a.prefs.Likes) >= 100 || (strings.HasPrefix(id, "r:") && len(a.prefs.Saved) >= 50)) {
		a.inform("收藏已满，请先移除一首", nil, nil)
		return
	}
	p := &pendingFavorite{id: id, liked: !t.Liked}
	a.pending = p
	p.timer = time.AfterFunc(likeDelay, func() {
		a.cx.Post(func() {
			if a.pending == p {
				a.commitFavorite()
			}
		})
	})
	a.problem = ""
	a.updatePlayer("")
	label := "已喜欢《" + t.Title + "》"
	if !p.liked {
		label = "已取消喜欢《" + t.Title + "》"
	}
	a.inform(label, func() bool {
		if a.pending == p {
			p.timer.Stop()
			a.pending = nil
			return true
		}
		return a.storeFavorite(id, t.Liked, t)
	}, nil)
}

func (a *nativeApp) commitFavorite() bool {
	p := a.pending
	if p == nil {
		return true
	}
	p.timer.Stop()
	a.pending = nil
	if a.storeFavorite(p.id, p.liked, nativeTrack{}) {
		return true
	}
	a.notice = ""
	a.updatePlayer("")
	a.inform("收藏未保存，已恢复原状态", nil, nil)
	return false
}
func (a *nativeApp) storeFavorite(id string, liked bool, undoSnapshot nativeTrack) bool {
	t, ok := a.track(id)
	if !ok {
		// A saved metadata-only item can disappear from the last local
		// collection when unliked offline. Undo must restore its snapshot.
		if !liked || undoSnapshot.ID != id || !strings.HasPrefix(id, "r:") {
			return false
		}
		t = undoSnapshot
		t.Liked = false
	}
	if t.Liked == liked {
		return true
	}
	if key, local := strings.CutPrefix(id, "l:"); local {
		return !a.importing && a.local.Like(key) == nil
	}
	before, saved := a.prefs.Likes, a.prefs.Saved
	if !liked {
		a.prefs.Likes = without(before, id)
		a.prefs.Saved = slices.DeleteFunc(slices.Clone(saved), func(x nativeTrack) bool { return x.ID == id })
	} else {
		a.prefs.Likes = append(slices.Clone(before), id)
		if strings.HasPrefix(id, "r:") {
			a.prefs.Saved = append(slices.Clone(saved), t)
		}
	}
	if !a.save() {
		a.prefs.Likes, a.prefs.Saved = before, saved
		return false
	}
	return true
}
func without(items []string, id string) []string {
	return slices.DeleteFunc(slices.Clone(items), func(v string) bool { return v == id })
}
func insertAt(items []string, at int, id string) []string {
	rest := without(items, id)
	if at < 0 {
		return rest
	}
	return slices.Insert(rest, min(at, len(rest)), id)
}

func (a *nativeApp) editQueue(kind, id string) {
	if _, ok := a.track(id); !ok {
		return
	}
	pos := slices.Index(a.queue, id)
	if id == a.current {
		a.notice = "这首正在播放，队列不变"
		a.refresh()
		return
	}
	next := -1
	label := "已移出播放队列"
	switch kind {
	case "enqueue", "play-next":
		if _, ok := a.asset(id, a.sourceFor(id)); !ok {
			a.fail("这首歌没有可用音频，试试其他来源")
			return
		}
		if kind == "play-next" {
			next = slices.Index(without(a.queue, id), a.current) + 1
			label = "已设为下一首"
		} else {
			if pos >= 0 {
				a.notice = "已在队列中"
				a.refresh()
				return
			}
			next = len(a.queue)
			label = "已加入播放队列"
		}
	case "dequeue":
		if pos < 0 {
			return
		}
	default:
		return
	}
	if pos == next {
		a.notice = "已是下一首"
		a.refresh()
		return
	}
	a.queue = insertAt(a.queue, next, id)
	a.inform(label, func() bool {
		// Do not remove a song that started playing after this action.
		if id != a.current || pos >= 0 {
			a.queue = insertAt(a.queue, pos, id)
		}
		return true
	}, nil)
}
func (a *nativeApp) clearHistory() {
	original := a.prefs.Recent
	if len(original) == 0 {
		return
	}
	a.prefs.Recent = nil
	if !a.save() {
		a.prefs.Recent = original
		a.refresh()
		return
	}
	a.inform("已清空播放记录", func() bool {
		current := a.prefs.Recent
		merged := slices.Clone(current)
		for _, id := range original {
			if !slices.Contains(merged, id) && len(merged) < 60 {
				merged = append(merged, id)
			}
		}
		a.prefs.Recent = merged
		if a.save() {
			return true
		}
		a.prefs.Recent = current
		return false
	}, nil)
}
func (a *nativeApp) addToMix(id string) {
	target := a.selected
	if _, ok := a.track(target); !ok {
		a.fail("这首歌已不在曲库中")
		return
	}
	for i := range a.prefs.Mixes {
		m := &a.prefs.Mixes[i]
		if m.ID != id {
			continue
		}
		if slices.Contains(m.Songs, target) {
			a.notice = "这首歌已在歌单里"
			a.refresh()
			return
		}
		if len(m.Songs) >= 50 {
			a.fail("这张歌单已满 50 首，请选择其他歌单")
			return
		}
		old := m.Songs
		m.Songs = append(slices.Clone(old), target)
		if !a.save() {
			m.Songs = old
			a.refresh()
			return
		}
		a.inform("已加入「"+m.Name+"」", func() bool {
			// Look up by stable ID: creating another list can move its slice.
			for i := range a.prefs.Mixes {
				m := &a.prefs.Mixes[i]
				if m.ID != id {
					continue
				}
				before := m.Songs
				m.Songs = without(before, target)
				if a.save() {
					return true
				}
				m.Songs = before
				return false
			}
			return false
		}, nil)
		return
	}
}

// Hide first; the copy and songs.json remain intact until the undo window
// closes. A crash before then favors keeping the file. Never touch the source.
func (a *nativeApp) removeLocal(id string) {
	key, ok := strings.CutPrefix(id, "l:")
	if !ok {
		return
	}
	if a.importing {
		a.fail("正在导入文件，请稍后再移除")
		return
	}
	if a.local.ReadOnly() {
		a.fail(localmedia.ErrLibraryReadOnly.Error())
		return
	}
	if _, ok := a.track(id); !ok {
		return
	}
	if !a.commitFavorite() {
		return
	}
	a.settleMessage()
	beforeQueue := slices.Clone(a.queue)
	at := slices.Index(a.queue, id)
	wasCurrent := a.current == id
	oldTime := a.p.position
	a.hidden = id
	a.queue = without(a.queue, id)
	if wasCurrent {
		a.p.stopCurrent()
		a.current = ""
		for _, next := range slices.Clone(a.queue) {
			if a.assign(next, a.sourceFor(next), false, false) {
				break
			}
		}
		if a.current == "" {
			if t, ok := catalog.ThemeFor(catalog.Style(a.theme)); ok {
				a.loadSamples(t)
			}
		}
	}
	fallback := a.current
	automaticQueue := slices.Clone(a.queue)
	restore := func() bool {
		a.hidden = ""
		resumeSelection := wasCurrent && a.current == fallback && !a.p.playing && a.p.position == 0
		if resumeSelection && slices.Equal(a.queue, automaticQueue) {
			a.queue = beforeQueue
		} else if at >= 0 {
			a.queue = insertAt(a.queue, at, id)
		}
		if resumeSelection {
			if a.assign(id, "local", false, false) && a.p.activeDuration() > 0 && oldTime > 0 {
				a.seek(float64(oldTime) / float64(a.p.activeDuration()))
			}
		}
		return true
	}
	a.tab("local")
	a.inform("已移出曲库，原文件保留", restore, func() {
		if err := a.local.Remove(key); err != nil {
			restore()
			a.notice = "移除失败，已恢复曲目"
			a.updatePlayer("")
		}
		a.hidden = ""
	})
}
