// Package gateway implements the optional, operator-owned platform bridge.
// It does not proxy audio/video, scrape platforms, or impersonate clients.
package gateway

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/shenjing023/interlude/internal/sources"
	"golang.org/x/time/rate"
)

type NetEase interface {
	// Login must isolate accounts by id. announce is called only with the
	// provider's own consent/QR URL; no passwords, cookies or tokens in replies.
	Login(ctx context.Context, id string, announce func(string)) error
	Fetch(ctx context.Context, id string, m sources.Call) (sources.Reply, error)
	Forget(id string)
}

var validCode = regexp.MustCompile(`^[A-Za-z0-9_-]{24,128}$`)
var providerID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,96}$`)

type server struct {
	files     NetEase
	youtube   sources.YouTubeSearch
	code      string
	mu        sync.Mutex
	users     map[string]*session
	limiter   *rate.Limiter
	ytLimiter *rate.Limiter
	ctx       context.Context
}

type session struct {
	cancel  context.CancelFunc
	expires time.Time
	status  string
	url     string
	allowed map[string]struct{}
	running bool
}

func New(ctx context.Context, code string, n NetEase, y sources.YouTubeSearch) (http.Handler, error) {
	if !validCode.MatchString(code) {
		return nil, errors.New("set a random Interlude access code (24–128 URL-safe characters)")
	}
	s := &server{
		files: n, youtube: y, code: code, users: make(map[string]*session), limiter: rate.NewLimiter(4, 16),
		ytLimiter: rate.NewLimiter(rate.Every(3*time.Second), 4), ctx: ctx,
	}
	go func() {
		t := time.NewTicker(25 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				s.expire(false)
			case <-ctx.Done():
				s.expire(true)
				return
			}
		}
	}()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/connect", s.serve)
	return mux, nil
}
func (s *server) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Interlude-Access")), []byte(s.code)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !s.limiter.Allow() {
		http.Error(w, "try later", http.StatusTooManyRequests)
		return
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "expected JSON", http.StatusUnsupportedMediaType)
		return
	}
	var m sources.Call
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(&m) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 11*time.Second)
	defer cancel()
	a := s.dispatch(ctx, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), m)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(a)
}
func (s *server) dispatch(ctx context.Context, id string, m sources.Call) sources.Reply {
	switch m.Action {
	case "capabilities":
		return sources.Reply{OK: true, NetEaseEnabled: s.files != nil, YouTubeEnabled: s.youtube.APIKey != ""}
	case sources.SearchYouTubeAction:
		if !s.ytLimiter.Allow() {
			return failure("YouTube 搜索请求过于频繁，请稍候")
		}
		items, next, err := s.youtube.Search(ctx, m.Query, m.Page)
		if err != nil {
			return failure(err.Error())
		}
		return sources.Reply{OK: true, Videos: items, Next: next}
	case "auth-logout":
		s.remove(id)
		return sources.Reply{OK: true, AuthStatus: "signed-out"}
	case "auth-status":
		return s.status(id)
	}
	if s.files == nil {
		return failure("此间奏服务尚未配置获批的网易云应用")
	}
	if m.Action == "auth-start" {
		return s.start(id)
	}
	switch m.Action {
	case "netease-my", "netease-recommend", "netease-daily", "netease-playlist", sources.SearchNetEaseAction:
		s.mu.Lock()
		user := s.users[id]
		if user == nil || user.status != "connected" || time.Now().After(user.expires) {
			s.mu.Unlock()
			return sources.Reply{Error: "请先在网易云音乐确认授权", AuthStatus: "signed-out"}
		}
		if user.running {
			s.mu.Unlock()
			return failure("歌单正在读取，请稍候")
		}
		if m.Action == "netease-playlist" {
			if _, ok := user.allowed[m.ID]; !ok || !providerID.MatchString(m.ID) {
				s.mu.Unlock()
				return failure("请先从自己的歌单列表打开")
			}
		}
		user.running = true
		s.mu.Unlock()
		out, err := s.files.Fetch(ctx, id, m)
		s.mu.Lock()
		user.running = false
		active := s.users[id] == user
		if active && err == nil {
			if len(user.allowed) > 1200 {
				user.allowed = make(map[string]struct{})
			}
			for _, v := range out.Playlists {
				if providerID.MatchString(v.ID) {
					user.allowed[v.ID] = struct{}{}
				}
			}
		}
		s.mu.Unlock()
		if !active {
			s.files.Forget(id)
			return failure("会话已断开")
		}
		if err != nil {
			if errors.Is(err, errSignedOut) {
				s.remove(id)
				return sources.Reply{Error: "网易云授权已失效，请重新扫码", AuthStatus: "expired"}
			}
			return failure(err.Error())
		}
		out.OK = true
		out.AuthStatus = "connected"
		return out
	default:
		return failure("不支持该操作")
	}
}
func (s *server) start(old string) sources.Reply {
	s.remove(old)
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return failure("无法创建授权会话")
	}
	id := base64.RawURLEncoding.EncodeToString(b[:])
	ctx, cancel := context.WithTimeout(s.ctx, 5*time.Minute)
	x := &session{cancel: cancel, expires: time.Now().Add(5 * time.Minute), status: "starting", allowed: make(map[string]struct{})}
	s.mu.Lock()
	if len(s.users) >= 24 {
		s.mu.Unlock()
		cancel()
		return failure("授权人数已达上限，请稍候")
	}
	s.users[id] = x
	s.mu.Unlock()
	go func() {
		defer cancel()
		err := s.files.Login(ctx, id, func(u string) {
			if !sources.ValidAuthURL(u) {
				return
			}
			s.mu.Lock()
			if s.users[id] == x && x.status == "starting" {
				x.status = "waiting"
				x.url = u
			}
			s.mu.Unlock()
		})
		s.mu.Lock()
		if s.users[id] != x {
			s.mu.Unlock()
			s.files.Forget(id)
			return
		}
		if err != nil || x.url == "" {
			x.status = "error"
			x.expires = time.Now().Add(25 * time.Second)
			x.url = ""
			s.mu.Unlock()
			s.files.Forget(id)
			return
		}
		x.status = "connected"
		x.url = ""
		x.expires = time.Now().Add(24 * time.Hour)
		s.mu.Unlock()
	}()
	r := s.status(id)
	r.Session = id
	return r
}
func (s *server) status(id string) sources.Reply {
	s.mu.Lock()
	defer s.mu.Unlock()
	x := s.users[id]
	if x == nil || time.Now().After(x.expires) {
		return sources.Reply{OK: true, AuthStatus: "signed-out"}
	}
	ans := sources.Reply{OK: true, AuthStatus: x.status, AuthURL: x.url, ExpiresAt: x.expires.Unix(), RetryAt: time.Now().Add(4 * time.Second).Unix()}
	if x.status == "error" {
		ans.AuthStatus = "expired"
		ans.Error = "未完成授权或网易云开放平台拒绝了此应用，请检查应用配置后重试。"
	}
	return ans
}
func (s *server) remove(id string) {
	s.mu.Lock()
	x := s.users[id]
	delete(s.users, id)
	s.mu.Unlock()
	if x != nil {
		x.cancel()
		s.files.Forget(id)
	}
}
func (s *server) expire(all bool) {
	var old []string
	s.mu.Lock()
	for id, x := range s.users {
		if all || time.Now().After(x.expires) {
			old = append(old, id)
		}
	}
	s.mu.Unlock()
	for _, id := range old {
		s.remove(id)
	}
}
func failure(m string) sources.Reply { return sources.Reply{Error: m} }
