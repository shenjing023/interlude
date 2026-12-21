package youtube

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearchAndAudioURL(t *testing.T) {
	var gotVisitorHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/youtubei/v1/visitor_id":
			_, _ = w.Write([]byte(`{"responseContext":{"visitorData":"test-visitor-token"}}`))
		case "/youtubei/v1/search":
			_, _ = w.Write([]byte(`{
				"contents": {
					"twoColumnSearchResultsRenderer": {
						"primaryContents": {
							"sectionListRenderer": {
								"contents": [{
									"itemSectionRenderer": {
										"contents": [
											{"videoRenderer":{"videoId":"short1","title":{"runs":[{"text":"Short"}]},"ownerText":{"runs":[{"text":"A"}]},"lengthText":{"simpleText":"0:18"}}},
											{"videoRenderer":{"videoId":"vid12345678","title":{"runs":[{"text":"Midnight City (Live)"}]},"ownerText":{"runs":[{"text":"M83"}]},"lengthText":{"simpleText":"4:03"}}}
										]
									}
								}]
							}
						}
					}
				}
			}`))
		case "/youtubei/v1/player":
			gotVisitorHeader = r.Header.Get("X-Goog-Visitor-Id")
			_, _ = w.Write([]byte(`{
				"playabilityStatus":{"status":"OK"},
				"videoDetails":{"lengthSeconds":"243"},
				"streamingData":{
					"adaptiveFormats":[
						{"url":"https://cdn.example/audio.webm","mimeType":"audio/webm; codecs=\"opus\"","bitrate":160000},
						{"url":"https://cdn.example/audio.m4a","mimeType":"audio/mp4; codecs=\"mp4a.40.2\"","bitrate":128000}
					]
				}
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient()
	c.baseURL = srv.URL

	tracks, err := c.SearchAudio(context.Background(), "Midnight City", 10)
	if err != nil {
		t.Fatalf("SearchAudio failed: %v", err)
	}
	if len(tracks) != 1 || tracks[0].VideoID != "vid12345678" || tracks[0].Author != "M83" || tracks[0].Duration != 243 {
		t.Fatalf("unexpected tracks: %+v", tracks)
	}

	st, err := c.AudioURL(context.Background(), "vid12345678")
	if err != nil {
		t.Fatalf("AudioURL failed: %v", err)
	}
	if gotVisitorHeader != "test-visitor-token" {
		t.Fatalf("expected X-Goog-Visitor-Id header, got %q", gotVisitorHeader)
	}
	if !strings.HasPrefix(st.URL, "https://cdn.example/audio.m4a?cpn=") || st.Ext != "m4a" || st.Quality != "AAC 128k" || st.Duration != 243 {
		t.Fatalf("unexpected stream: %+v", st)
	}
	if _, hasOrigin := st.Headers["Origin"]; hasOrigin {
		t.Fatalf("expected app stream headers to omit web Origin, got %+v", st.Headers)
	}
}

func TestAudioURLAggregatesProfileErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"playabilityStatus":{"status":"UNPLAYABLE","reason":"Sign in to confirm"}}`))
	}))
	defer srv.Close()

	c := NewClient()
	c.baseURL = srv.URL

	_, err := c.AudioURL(context.Background(), "vid12345678")
	if err == nil {
		t.Fatal("expected error when all InnerTube profiles fail")
	}
	msg := err.Error()
	for _, prof := range []string{"VISIONOS", "IOS", "ANDROID_VR", "ANDROID", "TV_EMBED"} {
		if !strings.Contains(msg, prof) {
			t.Fatalf("expected error to mention %s, got %q", prof, msg)
		}
	}
	if !strings.Contains(msg, "人机验证") {
		t.Fatalf("expected bot-check hint in error, got %q", msg)
	}
}
