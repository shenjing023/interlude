//go:build interlude_slim

package main

import "time"

// The trial only uses bundled tracks and its typed TSX state sink.
type legacyState struct{}

func (*controller) legacyLoaded(time.Duration)           {}
func (*controller) legacyPaneOpen() bool                 { return false }
func (*controller) legacyPlayback() (playbackItem, bool) { return playbackItem{}, false }
func (*controller) legacyAdvance(int, bool, bool) bool   { return false }
func (*controller) legacyStop() bool                     { return false }
func (*controller) legacySend(string, bool, string)      {}
