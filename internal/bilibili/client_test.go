package bilibili

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWBISignAndCleaners(t *testing.T) {
	if got := cleanTitle(`<em class="keyword">稻香</em> &amp; Live`); got != "稻香 & Live" {
		t.Fatalf("unexpected cleaned title: %q", got)
	}
	if got := parseDuration("04:15"); got != 255 {
		t.Fatalf("expected 255s, got %d", got)
	}
	if got := parseDuration("1:02:03"); got != 3723 {
		t.Fatalf("expected 3723s, got %d", got)
	}
	mk := computeMixinKey(strings.Repeat("a", 32) + strings.Repeat("b", 32))
	if len(mk) != 32 {
		t.Fatalf("expected 32-char mixin key, got %d", len(mk))
	}
	signed := signWBI(map[string]string{"keyword": "hello!"}, mk, 1700000000)
	if !strings.Contains(signed, "keyword=hello") || !strings.Contains(signed, "w_rid=") {
		t.Fatalf("unexpected signed query: %s", signed)
	}
}

func TestSearchAndAudioURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/x/frontend/finger/spi":
			_, _ = w.Write([]byte(`{"code":0,"data":{"b_3":"test-buvid3"}}`))
		case "/x/web-interface/nav":
			_, _ = w.Write([]byte(`{"code":0,"data":{"wbi_img":{"img_url":"https://i0.hdslb.com/bfs/wbi/7cd084941338484aae1ad9425b84077c.png","sub_url":"https://i0.hdslb.com/bfs/wbi/4932caff0ff746eab6f01bf08b70ac45.png"}}}`))
		case "/x/web-interface/wbi/search/type":
			if r.URL.Query().Get("w_rid") == "" {
				t.Errorf("missing w_rid")
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"result":[
				{"bvid":"BV1SHORT","title":"10秒切片","author":"UP","duration":"0:10"},
				{"bvid":"BV1MUSIC","title":"<em class=\"keyword\">夜航</em> 现场版","author":"间奏乐队","duration":"4:12"}
			]}}`))
		case "/x/web-interface/view":
			_, _ = w.Write([]byte(`{"code":0,"data":{"cid":123456,"duration":252}}`))
		case "/x/player/wbi/playurl":
			_, _ = w.Write([]byte(`{"code":0,"data":{"timelength":252000,"dash":{"audio":[
				{"id":30216,"baseUrl":"https://cdn.example/low.m4s","bandwidth":64000,"codecs":"mp4a.40.2"},
				{"id":30280,"baseUrl":"https://cdn.example/high.m4s","bandwidth":192000,"codecs":"mp4a.40.2"}
			]}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient()
	c.baseURL = srv.URL

	tracks, err := c.SearchAudio(context.Background(), "夜航", 10)
	if err != nil {
		t.Fatalf("SearchAudio failed: %v", err)
	}
	if len(tracks) != 1 || tracks[0].BVID != "BV1MUSIC" || tracks[0].Title != "夜航 现场版" || tracks[0].Duration != 252 {
		t.Fatalf("unexpected tracks: %+v", tracks)
	}

	st, err := c.AudioURL(context.Background(), "BV1MUSIC")
	if err != nil {
		t.Fatalf("AudioURL failed: %v", err)
	}
	if st.URL != "https://cdn.example/high.m4s" || st.Ext != "m4a" || st.Headers["Referer"] != defaultReferer {
		t.Fatalf("unexpected stream: %+v", st)
	}
}
