package main

import (
	"slices"
	"strings"
	"time"
)

// Transient UI operations live on the NSGo scope. Timers only enqueue work;
// identity checks keep expired callbacks from settling a newer interaction.
const undoWindow = 2 * time.Second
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
	if a.cache != nil && t.ID != "" {
		t.Cached = a.cache.Has(t.ID)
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
	if !t.Liked && (len(a.prefs.Likes) >= 100 || (strings.HasPrefix(id, "r:") && len(a.prefs.Saved) >= 50)) {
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
	a.rebuildPrefIndex()
	return true
}
func without(items []string, id string) []string {
	return slices.DeleteFunc(slices.Clone(items), func(v string) bool { return v == id })
}
