package main

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	maxSessionQueueTracks = 200
	maxSessionFileBytes   = 512 << 10
	sessionSaveInterval   = 8 * time.Second
	resumeEndThreshold    = 5 * time.Second
)

type playbackSession struct {
	CurrentID   string        `json:"current_id,omitempty"`
	PositionSec float64       `json:"position_sec,omitempty"`
	QueueTitle  string        `json:"queue_title,omitempty"`
	QueueListID string        `json:"queue_list_id,omitempty"`
	QueueIDs    []string      `json:"queue_ids,omitempty"`
	Tracks      []nativeTrack `json:"tracks,omitempty"`
}

func readPlaybackSession(file string) (playbackSession, error) {
	var s playbackSession
	f, err := os.Open(file)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxSessionFileBytes+1))
	if err != nil {
		return playbackSession{}, err
	}
	if len(data) > maxSessionFileBytes {
		return playbackSession{}, errors.New("playback session file too large")
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return playbackSession{}, err
	}
	return s, nil
}

func writePlaybackSession(file string, s playbackSession) error {
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(file), ".interlude-session-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}

func windowQueueIDs(ids []string, current string, limit int) []string {
	if limit <= 0 || len(ids) <= limit {
		return slices.Clone(ids)
	}
	idx := slices.Index(ids, current)
	if idx < 0 {
		return slices.Clone(ids[:limit])
	}
	start := idx - limit/2
	if start < 0 {
		start = 0
	}
	end := start + limit
	if end > len(ids) {
		end = len(ids)
		start = max(0, end-limit)
	}
	return slices.Clone(ids[start:end])
}

func (a *nativeApp) buildPlaybackSession() playbackSession {
	sess := playbackSession{
		CurrentID:   a.current,
		PositionSec: math.Max(0, a.p.position.Seconds()),
	}
	if len(a.playCtxIDs) > 0 {
		sess.QueueTitle = strings.TrimSpace(a.playCtxTitle)
		sess.QueueListID = strings.TrimSpace(a.playCtxListID)
		sess.QueueIDs = windowQueueIDs(a.playCtxIDs, a.current, maxSessionQueueTracks)
	}
	seen := make(map[string]struct{}, len(sess.QueueIDs)+1)
	addTrack := func(id string) {
		if id == "" {
			return
		}
		if _, dup := seen[id]; dup {
			return
		}
		if t, ok := a.rawTrack(id); ok {
			t.Cached = false
			seen[id] = struct{}{}
			sess.Tracks = append(sess.Tracks, t)
		}
	}
	addTrack(sess.CurrentID)
	for _, id := range sess.QueueIDs {
		addTrack(id)
	}
	return sess
}

func (a *nativeApp) saveSession(force bool) {
	if a.sessionPath == "" || a.p == nil {
		return
	}
	posSec := math.Floor(math.Max(0, a.p.position.Seconds()))
	if !force {
		if time.Since(a.lastSessionSave) < sessionSaveInterval {
			return
		}
		if a.current == a.lastSavedTrack && posSec == a.lastSavedPosSec {
			return
		}
	}
	sess := a.buildPlaybackSession()
	if err := writePlaybackSession(a.sessionPath, sess); err != nil {
		return
	}
	a.lastSessionSave = time.Now()
	a.lastSavedTrack = a.current
	a.lastSavedPosSec = posSec
}

func (a *nativeApp) restoreSession() {
	if a.sessionPath == "" || a.p == nil {
		return
	}
	sess, err := readPlaybackSession(a.sessionPath)
	if err != nil {
		return
	}
	a.ensurePrefIndex()
	for _, t := range sess.Tracks {
		if t.ID == "" {
			continue
		}
		if _, inSaved := a.savedMap[t.ID]; inSaved {
			continue
		}
		if _, inRemote := a.remoteTrack[t.ID]; !inRemote {
			a.remoteTrack[t.ID] = t
		}
	}
	if len(sess.QueueIDs) > 0 {
		filtered := make([]string, 0, len(sess.QueueIDs))
		for _, id := range sess.QueueIDs {
			if _, ok := a.rawTrack(id); ok {
				filtered = append(filtered, id)
			}
		}
		if len(filtered) > 0 {
			a.playCtxTitle = strings.TrimSpace(sess.QueueTitle)
			a.playCtxListID = strings.TrimSpace(sess.QueueListID)
			a.playCtxIDs = filtered
		}
	}
	if sess.CurrentID != "" {
		if t, ok := a.rawTrack(sess.CurrentID); ok {
			a.current = sess.CurrentID
			a.selected = sess.CurrentID
			pos := time.Duration(sess.PositionSec * float64(time.Second))
			dur := time.Duration(t.Seconds) * time.Second
			if pos < 0 || (dur > 0 && pos >= dur-resumeEndThreshold) {
				pos = 0
			}
			a.resumeTrackID = sess.CurrentID
			a.resumePos = pos
			a.p.position = pos
			a.lastSavedTrack = a.current
			a.lastSavedPosSec = math.Floor(pos.Seconds())
			a.lastSessionSave = time.Now()
		}
	}
}
