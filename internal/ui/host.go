// Package ui serves the approved, embedded visual edition to NSGo's WebView.
// No remote UI or audio URLs are accepted.
package ui

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/shenjing023/interlude/internal/catalog"
)

//go:embed index.html
var html string

//go:embed app.css
var css string

//go:embed native.js
var nativeJS string

//go:embed providers.js
var providersJS string

type Host struct {
	URL, Origin, Token string
	server             *http.Server
}
type boot struct {
	Style       catalog.Style   `json:"style"`
	Token       string          `json:"token"`
	Durations   []int           `json:"durations"`
	Preferences json.RawMessage `json:"preferences"`
}

const policy = "default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src data: 'self' https://i.ytimg.com; font-src data:; frame-src 'self' about:; connect-src 'none'; media-src 'none'; form-action 'none'; base-uri 'none'; object-src 'none'; frame-ancestors 'none'"

func Open(theme catalog.Theme, pref json.RawMessage) (*Host, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(b)
	seconds := make([]int, 0, len(theme.Tracks))
	for _, t := range theme.Tracks {
		seconds = append(seconds, t.Seconds)
	}
	raw, err := json.Marshal(boot{Style: theme.Key, Token: token, Durations: seconds, Preferences: pref})
	if err != nil {
		return nil, err
	}
	page := strings.Replace(html, "</title>", "</title><script>window.__INTERLUDE__="+string(raw)+";</script><style>"+css+"</style>", 1)
	page = strings.Replace(page, "</body>", "<script>"+nativeJS+"</script><script>"+providersJS+"</script></body>", 1)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	host := l.Addr().String()
	path := "/interlude/" + token
	server := &http.Server{ReadHeaderTimeout: 4 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 8 << 10}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.URL.Path != path || r.URL.RawQuery != "" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Length", fmt.Sprint(len(page)))
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(page))
		}
	})
	go func() { _ = server.Serve(l) }()
	origin := "http://" + host
	return &Host{URL: origin + path, Origin: origin, Token: token, server: server}, nil
}
func (h *Host) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	_ = h.server.Shutdown(ctx)
}
