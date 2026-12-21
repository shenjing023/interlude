package main

import (
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/shenjing023/interlude/internal/state"
)

type prefsState struct {
	path           string
	prefs          nativePrefs
	prefsProtected bool
	likedSet       map[string]struct{}
	likedPtr       *string
	likedLen       int
	savedMap       map[string]nativeTrack
	savedPtr       *nativeTrack
	savedLen       int
}

func newPrefsState() prefsState {
	return prefsState{
		likedSet: map[string]struct{}{},
		savedMap: map[string]nativeTrack{},
	}
}

func (a *nativeApp) loadPrefs(path string) (bool, error) {
	if path == "" {
		return false, nil
	}
	saved, existed, err := state.ReadFile(path)
	if err != nil {
		a.prefsProtected = true
		a.problem = "配置文件读取失败，已保留原文件，请检查后恢复"
		return existed, err
	}
	if len(saved.Prefs) > 0 {
		var loaded nativePrefs
		if err := json.Unmarshal(saved.Prefs, &loaded); err != nil {
			a.prefsProtected = true
			a.problem = "配置文件解析失败，已保留原文件，请检查后恢复"
			return true, err
		}
		a.prefs = loaded
	}
	return existed, nil
}

func (a *nativeApp) save() bool {
	if a.path == "" {
		return true
	}
	if a.prefsProtected {
		a.notice = "原配置文件异常，已保留原文件，暂不覆盖写入"
		return false
	}
	b, err := json.Marshal(a.prefs)
	if err == nil && !state.ValidPrefs(b) {
		a.notice = "本地存储空间已满，未保存更改"
		return false
	}
	if err == nil {
		err = state.Write(a.path, state.Local{Prefs: b})
	}
	if err != nil {
		a.notice = "无法写入本地存储，请检查可用空间"
		return false
	}
	return true
}

func (a *nativeApp) recoverProtectedPrefs() {
	if !a.prefsProtected || a.path == "" {
		return
	}
	backupPath := a.path + ".corrupt-" + time.Now().Format("20060102-150405") + ".bak"
	if err := os.Rename(a.path, backupPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		a.fail("备份损坏配置失败，请检查存储权限")
		return
	}
	a.prefsProtected = false
	if !a.save() {
		a.prefsProtected = true
		a.fail("重置本地配置失败，请检查可用空间")
		return
	}
	a.problem = ""
	a.inform("已备份损坏配置并恢复保存功能", nil, nil)
	a.refresh()
}

func (a *nativeApp) rebuildPrefIndex() {
	likes := make(map[string]struct{}, len(a.prefs.Likes))
	for _, id := range a.prefs.Likes {
		likes[id] = struct{}{}
	}
	saved := make(map[string]nativeTrack, len(a.prefs.Saved))
	for _, t := range a.prefs.Saved {
		if t.ID != "" {
			saved[t.ID] = t
		}
	}
	a.likedSet = likes
	a.likedLen = len(a.prefs.Likes)
	if a.likedLen > 0 {
		a.likedPtr = &a.prefs.Likes[0]
	} else {
		a.likedPtr = nil
	}
	a.savedMap = saved
	a.savedLen = len(a.prefs.Saved)
	if a.savedLen > 0 {
		a.savedPtr = &a.prefs.Saved[0]
	} else {
		a.savedPtr = nil
	}
}

func (a *nativeApp) ensurePrefIndex() {
	var lp *string
	if len(a.prefs.Likes) > 0 {
		lp = &a.prefs.Likes[0]
	}
	var sp *nativeTrack
	if len(a.prefs.Saved) > 0 {
		sp = &a.prefs.Saved[0]
	}
	if lp != a.likedPtr || len(a.prefs.Likes) != a.likedLen || sp != a.savedPtr || len(a.prefs.Saved) != a.savedLen {
		a.rebuildPrefIndex()
	}
}
