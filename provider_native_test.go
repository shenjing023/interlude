//go:build !interlude_slim

package main

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/shenjing023/interlude/internal/sources"
)

func TestVideoPageIsExplicitForegroundPlayback(t *testing.T) {
	for _, v := range []sources.Video{
		{Provider: sources.YouTube, ID: "M7lc1UVf-VE"},
		{Provider: sources.Bilibili, ID: "BV1B7411m7LV"},
	} {
		page := embeddedVideo(v)
		if !strings.Contains(page, "<iframe") || !strings.Contains(page, "min-height:200px") || !strings.Contains(page, "autoplay=0") || !strings.Contains(page, "strict-origin-when-cross-origin") {
			t.Fatal("missing visible official playback controls or launch posture")
		}
		if strings.Contains(page, "nsgo") || strings.Contains(page, "localhost") || strings.Contains(page, "audio-only") {
			t.Fatal("video page unexpectedly exposes the native bridge or pure-audio path")
		}
	}
	if x := embeddedVideo(sources.Video{Provider: "other", ID: "https://invalid"}); x != "" {
		t.Fatal("unsupported embed")
	}
	policy := paneAccess{provider: sources.Bilibili, search: true}
	if !policy.Allows(core.AccessRequest{Permission: core.AccessWebView, Resource: "https://search.bilibili.com/all?keyword=song"}) {
		t.Fatal("provider navigation refused")
	}
	for _, target := range []string{
		"http://search.bilibili.com/", "https://127.0.0.1:1234/interlude/token",
		"https://search.bilibili.com.foreign.invalid/", "file:///tmp/private",
	} {
		if policy.Allows(core.AccessRequest{Permission: core.AccessWebView, Resource: target}) {
			t.Fatalf("untrusted top-level navigation: %s", target)
		}
	}
}
