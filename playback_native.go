package main

import "time"

// playbackItem is the native player's description of the active item. UI
// themes and source adapters do not decide how it is opened or published.
type playbackItem struct {
	uri, title, artist, album string
	duration                  time.Duration
}

func (p *controller) activeItem() playbackItem {
	if p.demoPick.ID != "" {
		t := p.demoTrack
		return playbackItem{uri: "asset:" + t.Asset, title: t.Title, artist: t.Artist, album: "间奏 · 演示试听", duration: time.Duration(t.Seconds) * time.Second}
	}
	if p.localTrack.ID != "" {
		t := p.localTrack
		return playbackItem{uri: p.local.Path(t), title: t.Title, artist: "本地媒体", album: "间奏 · 本地曲库", duration: p.localLength}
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
	if p.demoPick.ID != "" {
		p.nextDemo(dir, play, ended)
		return
	}
	if p.localTrack.ID != "" {
		p.nextLocal(dir, play, ended)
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
	if p.demoPick.ID != "" {
		p.stopDemo()
		return
	}
	if p.localTrack.ID != "" {
		p.stopLocal()
		return
	}
	p.closePlayer()
	p.position = 0
	p.session = false
	p.cx.ClearNowPlaying()
	p.send("state", true, "")
}
