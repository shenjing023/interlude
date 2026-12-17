package sources

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPublicEmbedsAndLinks(t *testing.T) {
	for _, tt := range []struct{ p, raw, want string }{
		{YouTube, "https://youtu.be/M7lc1UVf-VE?si=abc", "https://www.youtube.com/embed/M7lc1UVf-VE?playsinline=1&autoplay=0"},
		{YouTube, "https://www.youtube.com/watch?v=M7lc1UVf-VE", "https://www.youtube.com/embed/M7lc1UVf-VE?playsinline=1&autoplay=0"},
		{Bilibili, "https://www.bilibili.com/video/BV1B7411m7LV/?p=2", "https://player.bilibili.com/player.html?autoplay=0&bvid=BV1B7411m7LV&p=2"},
		{Bilibili, "https://player.bilibili.com/player.html?bvid=BV1B7411m7LV", "https://player.bilibili.com/player.html?autoplay=0&bvid=BV1B7411m7LV"},
	} {
		v, err := ParseVideo(tt.p, tt.raw)
		if err != nil || v.Embed() != tt.want {
			t.Errorf("%s: %v %s", tt.raw, err, v.Embed())
		}
	}
	for _, raw := range []string{"https://youtube.com.evil.example/watch?v=M7lc1UVf-VE", "https://youtu.be@evil.example/M7lc1UVf-VE", "javascript:alert(1)", "https://www.youtube.com:8443/watch?v=M7lc1UVf-VE", "https://youtu.be/M7lc1UVf-VE/inject", "https://www.youtube.com/watch?v=%3Ciframe%3E"} {
		if v, err := ParseVideo(YouTube, raw); err == nil && v.Valid() {
			t.Errorf("untrusted value accepted: %q", raw)
		}
	}
	if x := OfficialSearch(Bilibili, "海风&a=1"); !strings.Contains(x, "keyword=%E6%B5%B7%E9%A3%8E%26a%3D1") {
		t.Fatal(x)
	}
}

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestYouTubeSearchUsesOfficialEndpoint(t *testing.T) {
	s := YouTubeSearch{APIKey: "fixture", HTTP: &http.Client{Transport: testTransport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		if r.URL.Host != "www.googleapis.com" || r.URL.Path != "/youtube/v3/search" || q.Get("videoEmbeddable") != "true" || q.Get("videoSyndicated") != "true" || q.Get("q") != "日落" || r.Header.Get("X-Goog-Api-Key") != "fixture" || q.Has("key") {
			t.Fatal(r.URL, r.Header)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"nextPageToken":"CAEQAA","items":[{"id":{"videoId":"M7lc1UVf-VE"},"snippet":{"title":"Title","channelTitle":"Channel","thumbnails":{"medium":{"url":"https://i.ytimg.com/vi/M7lc1UVf-VE/mqdefault.jpg"}}}},{"id":{"videoId":"../../BAD"}}]}`))}, nil
	})}}
	v, next, err := s.Search(context.Background(), "日落", "")
	if err != nil || len(v) != 1 || v[0].Title != "Title" || v[0].Channel != "Channel" || v[0].Thumbnail == "" || next != "CAEQAA" {
		t.Fatal(v, next, err)
	}
}
