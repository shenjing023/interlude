package netease

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestEncryptWEAPI(t *testing.T) {
	params, encSecKey, err := EncryptWEAPI(map[string]any{"uid": 12345, "limit": 30})
	if err != nil {
		t.Fatalf("EncryptWEAPI failed: %v", err)
	}
	if params == "" {
		t.Fatal("empty params")
	}
	if len(encSecKey) != 256 {
		t.Fatalf("expected 256 hex chars for encSecKey, got %d", len(encSecKey))
	}
}

func TestQRLoginAndPlaylistFlow(t *testing.T) {
	var sawCookie string
	var detailBatched bool

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		switch r.URL.Path {
		case "/api/login/qrcode/unikey":
			if r.Form.Get("type") != "3" {
				t.Fatalf("expected type=3, got %q", r.Form.Get("type"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 200, "unikey": "abc-key-123"})
		case "/api/login/qrcode/client/login":
			if r.Form.Get("type") != "3" || r.Form.Get("key") != "abc-key-123" {
				t.Fatalf("unexpected qr check form: %v", r.Form)
			}
			http.SetCookie(w, &http.Cookie{Name: "MUSIC_U", Value: "token-xyz"})
			http.SetCookie(w, &http.Cookie{Name: "__csrf", Value: "csrf-789"})
			http.SetCookie(w, &http.Cookie{Name: "NMTID", Value: "ignored"})
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 803, "message": "授权登陆成功"})
		case "/weapi/w/nuser/account/get":
			sawCookie = r.Header.Get("Cookie")
			if r.Form.Get("params") == "" || len(r.Form.Get("encSecKey")) != 256 {
				t.Fatal("missing weapi form params")
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":    200,
				"account": map[string]any{"id": 42, "vipType": 11},
				"profile": map[string]any{"userId": 42, "nickname": "间奏听众"},
			})
		case "/weapi/user/playlist":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200,
				"playlist": []map[string]any{
					{"id": 1001, "name": "我喜欢的音乐", "coverImgUrl": "http://example.invalid/cover/a.jpg", "playCount": 74893, "trackCount": 2, "subscribed": false, "creator": map[string]any{"userId": 42, "nickname": "间奏听众"}},
				},
			})
		case "/weapi/personalized/playlist":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200,
				"result": []map[string]any{
					{"id": 2001, "name": "深夜散步", "picUrl": "http://example.invalid/cover/b.jpg", "playCount": 5310000, "trackCount": 32, "copywriter": "编辑推荐"},
				},
			})
		case "/weapi/v6/playlist/detail":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200,
				"privileges": []map[string]any{
					{"id": 501, "st": 0},
				},
				"playlist": map[string]any{
					"id":         1001,
					"name":       "我喜欢的音乐",
					"trackCount": 3,
					"tracks": []map[string]any{
						{"id": 501, "name": "雨夜微光", "dt": 215000, "fee": 0, "ar": []map[string]any{{"name": "林间"}}},
					},
					"trackIds": []map[string]any{
						{"id": 501},
						{"id": 502},
						{"id": 503},
					},
				},
			})
		case "/weapi/v3/song/detail":
			detailBatched = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200,
				"songs": []map[string]any{
					{"id": 502, "name": "雾窗慢板", "dt": 180000, "fee": 1, "ar": []map[string]any{{"name": "远山"}}},
					{"id": 503, "name": "无版权曲目", "dt": 160000, "fee": 0, "ar": []map[string]any{{"name": "旧日"}}},
				},
				"privileges": []map[string]any{
					{"id": 502, "st": 0},
					{"id": 503, "st": -200},
				},
			})
		case "/weapi/song/enhance/player/url/v1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200,
				"data": []map[string]any{
					{
						"id":            502,
						"url":           "http://example.invalid/test/502.mp3",
						"level":         "exhigh",
						"type":          "mp3",
						"time":          30000,
						"freeTrialInfo": map[string]any{"start": 0, "end": 30},
					},
				},
			})
		case "/weapi/song/lyric":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200,
				"lrc":  map[string]any{"lyric": "[00:01.00]第一句歌词\n[00:05.50]第二句歌词\n"},
			})
		default:
			http.NotFound(w, r)
		}
	})

	client := &Client{
		BaseURL:      "https://music.163.com",
		InterfaceURL: "https://interface.music.163.com",
		HTTP: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				return rec.Result(), nil
			}),
		},
	}
	ctx := context.Background()

	key, qrURL, err := client.QRCreateKey(ctx)
	if err != nil {
		t.Fatalf("QRCreateKey: %v", err)
	}
	if key != "abc-key-123" || !strings.Contains(qrURL, "codekey=abc-key-123") {
		t.Fatalf("unexpected key/url: %q %q", key, qrURL)
	}

	st, err := client.QRCheck(ctx, key)
	if err != nil {
		t.Fatalf("QRCheck: %v", err)
	}
	if st.Status != "connected" || st.Session.MusicU != "token-xyz" || st.Session.CSRF != "csrf-789" {
		t.Fatalf("unexpected QRCheck status: %+v", st)
	}

	acc, err := client.Account(ctx, st.Session)
	if err != nil {
		t.Fatalf("Account: %v", err)
	}
	if acc.UserID != 42 || acc.Nickname != "间奏听众" || acc.VIPType != 11 {
		t.Fatalf("unexpected account: %+v", acc)
	}
	if !strings.Contains(sawCookie, "os=pc") || !strings.Contains(sawCookie, "appver=") || !strings.Contains(sawCookie, "MUSIC_U=token-xyz") {
		t.Fatalf("missing required cookie header fields: %q", sawCookie)
	}

	lists, err := client.UserPlaylists(ctx, st.Session, acc.UserID, 50, 0)
	if err != nil || len(lists) != 1 || lists[0].ID != "1001" || lists[0].CoverURL != "https://example.invalid/cover/a.jpg?param=300y300" || lists[0].PlayCount != 74893 {
		t.Fatalf("UserPlaylists: err=%v lists=%+v", err, lists)
	}

	pubRecs, err := client.RecommendPlaylists(ctx, Session{})
	if err != nil || len(pubRecs) != 1 || pubRecs[0].ID != "2001" || pubRecs[0].CoverURL != "https://example.invalid/cover/b.jpg?param=300y300" || pubRecs[0].PlayCount != 5310000 {
		t.Fatalf("anonymous RecommendPlaylists: err=%v recs=%+v", err, pubRecs)
	}

	detail, err := client.PlaylistTracks(ctx, st.Session, "1001")
	if err != nil {
		t.Fatalf("PlaylistTracks: %v", err)
	}
	if !detailBatched || len(detail.Tracks) != 3 || detail.Tracks[1].ID != "502" || detail.TrackCount != 3 || detail.Truncated {
		t.Fatalf("expected batched full playlist, batched=%v detail=%+v", detailBatched, detail)
	}
	if detail.Tracks[0].VIP || !detail.Tracks[1].VIP || detail.Tracks[0].Unavailable || !detail.Tracks[2].Unavailable {
		t.Fatalf("unexpected VIP/Unavailable flags: %+v", detail.Tracks)
	}

	stream, err := client.SongURL(ctx, st.Session, "502", "exhigh")
	if err != nil {
		t.Fatalf("SongURL: %v", err)
	}
	if !strings.HasPrefix(stream.URL, "https://") || !stream.Trial || stream.Duration != 30 {
		t.Fatalf("unexpected stream: %+v", stream)
	}

	lyrics, err := client.SongLyrics(ctx, st.Session, "502")
	if err != nil || len(lyrics) != 2 || lyrics[0] != "第一句歌词" {
		t.Fatalf("SongLyrics: err=%v lyrics=%+v", err, lyrics)
	}
}

func TestIntelligenceList(t *testing.T) {
	var sawPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/weapi/playmode/intelligence/list":
			_, _ = w.Write([]byte(`{
				"code": 200,
				"data": [
					{
						"id": 101,
						"recommended": false,
						"songInfo": {
							"id": 101,
							"name": "老歌红心",
							"dt": 210000,
							"fee": 0,
							"ar": [{"name": "歌手A"}],
							"al": {"name": "专辑A", "picUrl": "http://example.invalid/a.jpg"}
						}
					},
					{
						"id": 202,
						"recommended": true,
						"songInfo": {
							"id": 202,
							"name": "心动新歌",
							"dt": 195000,
							"fee": 1,
							"ar": [{"name": "歌手B"}],
							"al": {"name": "专辑B", "picUrl": "https://example.invalid/b.jpg"}
						}
					}
				]
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{BaseURL: srv.URL, InterfaceURL: srv.URL, HTTP: srv.Client()}
	items, err := client.IntelligenceList(context.Background(), Session{MusicU: "u123"}, "101", "9999", "", 1)
	if err != nil {
		t.Fatalf("IntelligenceList: %v", err)
	}
	if sawPath != "/weapi/playmode/intelligence/list" {
		t.Fatalf("unexpected path: %q", sawPath)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].ID != "101" || items[0].Recommended || items[0].VIP {
		t.Fatalf("unexpected item[0]: %+v", items[0])
	}
	if items[1].ID != "202" || !items[1].Recommended || !items[1].VIP {
		t.Fatalf("unexpected item[1]: %+v", items[1])
	}
	if _, err := client.IntelligenceList(context.Background(), Session{}, "101", "9999", "", 1); err == nil {
		t.Fatal("expected error when session is invalid")
	}
}
