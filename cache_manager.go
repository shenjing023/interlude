package main

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/shenjing023/interlude/internal/audiocache"
)

const maxConcurrentCacheDownloads = 2

type activeCacheTask struct {
	cancel context.CancelFunc
	seq    uint64
}

type cacheState struct {
	cache            *audiocache.Cache
	searchCache      map[string]cachedSearchResult
	accountCache     map[string]time.Time
	prefetchInFlight map[string]bool
	prefetchTimer    *time.Timer
	cacheSem         chan struct{}
	cacheTasks       map[string]activeCacheTask
	cacheTimers      map[string]*time.Timer
	cacheTaskSeq     uint64
	remoteTrack      map[string]nativeTrack
	remoteMix        map[string]nativeCollection
	remoteMixTouch   map[string]uint64
	mixTouchSeq      uint64
	remotePages      map[string][]string
	remoteURL        map[string]cachedNeteaseStream
	remoteLyrics     map[string][]nativeLyric
	lyricsLoading    map[string]bool
}

func newCacheState() cacheState {
	return cacheState{
		searchCache:      map[string]cachedSearchResult{},
		accountCache:     map[string]time.Time{},
		prefetchInFlight: map[string]bool{},
		cacheSem:         make(chan struct{}, maxConcurrentCacheDownloads),
		cacheTasks:       map[string]activeCacheTask{},
		cacheTimers:      map[string]*time.Timer{},
		remoteTrack:      map[string]nativeTrack{},
		remoteMix:        map[string]nativeCollection{},
		remoteMixTouch:   map[string]uint64{},
		remotePages:      map[string][]string{},
		remoteURL:        map[string]cachedNeteaseStream{},
		remoteLyrics:     map[string][]nativeLyric{},
		lyricsLoading:    map[string]bool{},
	}
}

func (a *nativeApp) touchRemoteMix(id string) {
	if id == "" {
		return
	}
	if a.remoteMixTouch == nil {
		a.remoteMixTouch = map[string]uint64{}
	}
	a.mixTouchSeq++
	a.remoteMixTouch[id] = a.mixTouchSeq
}

func (a *nativeApp) cancelAllCacheDownloads() {
	for id, t := range a.cacheTimers {
		if t != nil {
			t.Stop()
		}
		delete(a.cacheTimers, id)
	}
	for id, task := range a.cacheTasks {
		if task.cancel != nil {
			task.cancel()
		}
		delete(a.cacheTasks, id)
	}
}

func (a *nativeApp) cancelStaleCacheDownloads(keep ...string) {
	keepSet := make(map[string]struct{}, len(keep))
	for _, id := range keep {
		if id != "" {
			keepSet[id] = struct{}{}
		}
	}
	for id, t := range a.cacheTimers {
		if _, ok := keepSet[id]; !ok {
			if t != nil {
				t.Stop()
			}
			delete(a.cacheTimers, id)
		}
	}
	for id, task := range a.cacheTasks {
		if _, ok := keepSet[id]; !ok {
			if task.cancel != nil {
				task.cancel()
			}
			delete(a.cacheTasks, id)
		}
	}
}

func (a *nativeApp) pruneRemoteCaches() {
	const (
		maxRemoteMixes  = 20
		maxRemoteTracks = 600
	)
	if len(a.remoteMix) > maxRemoteMixes {
		protectedMix := map[string]struct{}{}
		if a.playlist != "" {
			protectedMix[a.playlist] = struct{}{}
		}
		if a.playCtxListID != "" {
			protectedMix[a.playCtxListID] = struct{}{}
		}
		if a.heartPlaylistID != "" {
			protectedMix["r:"+a.heartPlaylistID] = struct{}{}
		}
		listedMix := map[string]struct{}{}
		for _, page := range []string{"cloud", "recommend"} {
			for _, id := range a.remotePages[page] {
				listedMix[id] = struct{}{}
			}
		}
		var detailedIDs []string
		var unlistedIDs []string
		for id, m := range a.remoteMix {
			if _, keep := protectedMix[id]; keep {
				continue
			}
			if len(m.Songs) > 0 || len(m.TrackIDs) > 0 {
				detailedIDs = append(detailedIDs, id)
			} else if _, inList := listedMix[id]; !inList {
				unlistedIDs = append(unlistedIDs, id)
			}
		}
		sortByLRU := func(ids []string) {
			slices.SortFunc(ids, func(x, y string) int {
				tx, ty := a.remoteMixTouch[x], a.remoteMixTouch[y]
				if tx < ty {
					return -1
				}
				if tx > ty {
					return 1
				}
				return strings.Compare(x, y)
			})
		}
		sortByLRU(unlistedIDs)
		for _, id := range unlistedIDs {
			if len(a.remoteMix) <= maxRemoteMixes {
				break
			}
			delete(a.remoteMix, id)
			delete(a.remoteMixTouch, id)
		}
		sortByLRU(detailedIDs)
		keepDetailed := max(0, maxRemoteMixes-len(protectedMix))
		if len(detailedIDs) > keepDetailed {
			for _, id := range detailedIDs[:len(detailedIDs)-keepDetailed] {
				if _, inList := listedMix[id]; inList {
					m := a.remoteMix[id]
					m.Songs = nil
					m.TrackIDs = nil
					m.PageErr = ""
					a.remoteMix[id] = m
				} else {
					delete(a.remoteMix, id)
					delete(a.remoteMixTouch, id)
				}
			}
		}
	}
	if len(a.remoteTrack) <= maxRemoteTracks {
		return
	}
	keep := make(map[string]struct{}, len(a.prefs.Likes)+len(a.playCtxIDs)+len(a.searchRows)+32)
	if a.current != "" {
		keep[a.current] = struct{}{}
	}
	for _, id := range a.prefs.Likes {
		keep[id] = struct{}{}
	}
	for _, id := range a.playCtxIDs {
		keep[id] = struct{}{}
	}
	for _, t := range a.searchRows {
		keep[t.ID] = struct{}{}
	}
	for _, ids := range a.remotePages {
		for _, id := range ids {
			keep[id] = struct{}{}
		}
	}
	if m, ok := a.remoteMix[a.playlist]; ok {
		for _, id := range m.Songs {
			keep[id] = struct{}{}
		}
	}
	if a.playCtxListID != "" {
		if m, ok := a.remoteMix[a.playCtxListID]; ok {
			for _, id := range m.Songs {
				keep[id] = struct{}{}
			}
		}
	}
	for id := range a.remoteTrack {
		if _, ok := keep[id]; !ok {
			delete(a.remoteTrack, id)
			delete(a.remoteLyrics, id)
			delete(a.remoteURL, id)
		}
	}
}
