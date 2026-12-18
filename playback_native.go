package main

import "time"

// playbackItem is the native player's description of the active item. UI
// themes and source adapters do not decide how it is opened or published.
type playbackItem struct {
	uri, title, artist, album, ext string
	headers                        map[string]string
	duration                       time.Duration
}

func (p *controller) activeItem() playbackItem {
	if p.nativeItem != nil {
		return *p.nativeItem
	}
	if t, ok := p.legacyPlayback(); ok {
		return t
	}
	t, _ := p.theme.Track(p.index)
	return playbackItem{uri: "asset:" + t.Asset, title: t.Title, artist: t.Artist, album: "间奏 · 本地示例", duration: t.Duration()}
}
func (p *controller) activeDuration() time.Duration { return p.activeItem().duration }

// nextIndex keeps all queue types consistent without a separate queue layer.
func nextIndex(current, dir, n int) int {
	if n == 0 {
		return -1
	}
	if current < 0 {
		return 0
	}
	return (current + dir%n + n) % n
}
func (p *controller) advance(dir int, ended bool) {
	play := p.playing || ended
	if p.nativeAdvance != nil {
		p.nativeAdvance(dir, play, ended)
		return
	}
	if p.legacyAdvance(dir, play, ended) {
		return
	}
	n := p.next(dir)
	if n == p.index {
		p.rewindSelected(play, ended)
	} else {
		p.selectTrack(n, 0, play)
	}
	p.send("state", true, "")
}
func (p *controller) rewindSelected(play, ended bool) {
	p.seek(0)
	if ended && p.player != nil && p.playing {
		p.player.Play(nil)
		return
	}
	p.set(play)
}
func (p *controller) stopCurrent() {
	if p.legacyStop() {
		return
	}
	p.closePlayer()
	p.position = 0
	p.session = false
	p.cx.ClearNowPlaying()
	p.send("state", true, "")
}
