package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shenjing023/interlude/internal/sources"
)

type testNetEase struct{ cancelled atomic.Int64 }

func (n *testNetEase) Login(ctx context.Context, id string, ann func(string)) error {
	ann("https://music.163.com/login?id=" + id[:3])
	return nil
}
func (n *testNetEase) Fetch(_ context.Context, id string, m sources.Call) (sources.Reply, error) {
	if m.Action == "netease-playlist" {
		return sources.Reply{Tracks: []sources.Track{{ID: "track", Title: "Reserved to one account"}}}, nil
	}
	return sources.Reply{Playlists: []sources.Playlist{{ID: id[:7], Name: "Private list"}}}, nil
}
func (n *testNetEase) Forget(string) { n.cancelled.Add(1) }

func TestAccountIsolationAndExpiry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	n := &testNetEase{}
	const code = "Interlude_service_code_test_012345"
	s, err := New(ctx, code, n, sources.YouTubeSearch{})
	if err != nil {
		t.Fatal(err)
	}
	call := func(action, auth, playlist string) sources.Reply {
		raw, _ := json.Marshal(sources.Call{Action: action, ID: playlist})
		r := httptest.NewRequest(http.MethodPost, "/v1/connect", bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Interlude-Access", code)
		if auth != "" {
			r.Header.Set("Authorization", "Bearer "+auth)
		}
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, r)
		if rec.Code != 200 {
			t.Fatal(rec.Code, rec.Body.String())
		}
		out := sources.Reply{}
		if err = json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	a, b := call("auth-start", "", ""), call("auth-start", "", "")
	if a.Session == "" || a.Session == b.Session {
		t.Fatal("sessions not isolated")
	}
	for _, token := range []string{a.Session, b.Session} {
		for attempt := 0; attempt < 3; attempt++ {
			time.Sleep(5 * time.Millisecond)
			if r := call("auth-status", token, ""); r.AuthStatus == "connected" {
				if r.AuthURL != "" || r.Session != "" {
					t.Fatal("private auth data leaked")
				}
				break
			} else if attempt == 2 {
				t.Fatal(r)
			}
		}
	}
	aLists := call("netease-my", a.Session, "")
	if !aLists.OK || len(aLists.Playlists) != 1 {
		t.Fatal(aLists)
	}
	bLists := call("netease-my", b.Session, "")
	if !bLists.OK || len(bLists.Playlists) != 1 || bLists.Playlists[0].ID == aLists.Playlists[0].ID {
		t.Fatal(bLists)
	}
	if r := call("netease-playlist", b.Session, aLists.Playlists[0].ID); r.OK {
		t.Fatal("cross-account private list permitted")
	}
	if r := call("netease-playlist", a.Session, aLists.Playlists[0].ID); !r.OK || len(r.Tracks) != 1 {
		t.Fatal(r)
	}
	if r := call("auth-logout", a.Session, ""); !r.OK || n.cancelled.Load() != 1 {
		t.Fatal(r)
	}
	if r := call("netease-my", a.Session, ""); r.OK || r.AuthStatus != "signed-out" {
		t.Fatal(r)
	}
	if r := call("netease-my", b.Session, ""); !r.OK {
		t.Fatal("logout affected a different account", r)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/connect", strings.NewReader("{}"))
	resp := httptest.NewRecorder()
	s.ServeHTTP(resp, req)
	if resp.Code != http.StatusUnauthorized {
		t.Fatal(resp.Code)
	}
}
func TestOfficialCLIResponseFormValidation(t *testing.T) {
	if s := findAuthURL("QR https://music.163.com/login?id=123"); s == "" {
		t.Fatal("not recognized")
	}
	for _, bad := range []string{"https://music.163.com.evil.invalid/login", "https://music.163.com@evil.invalid/", "file:///etc/passwd"} {
		if s := findAuthURL(bad); s != "" {
			t.Fatal("ambiguous QR accepted", bad)
		}
	}
	if signedIn([]byte("未登录")) || !signedIn([]byte(`{"loggedIn": true}`)) {
		t.Fatal("ambiguous login status")
	}
	out, err := records([]byte(`[NOTICE] 正在读取
 {"data":{"playlists":[{"encryptedId":"licensed_ref","name":"测试歌单","trackCount":12}],"accessToken":"should-not-leave-server"}}`), "歌单")
	if err != nil || len(out) != 1 {
		t.Fatal(err, out)
	}
	v := playlists(out)
	d, _ := json.Marshal(v)
	if len(v) != 1 || v[0].Count != 12 || strings.Contains(string(d), "should-not") {
		t.Fatal(v)
	}
}
