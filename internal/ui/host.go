// Package ui serves the approved, embedded visual edition to NSGo's WebView.
// No remote UI or audio URLs are accepted.
package ui

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"time"

	"encoding/base64"
	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/demoflow"
	"github.com/shenjing023/interlude/internal/sources"
	"rsc.io/qr"
)

//go:embed index.html
var html string

//go:embed app.css
var css string

//go:embed native.js
var nativeJS string

//go:embed providers.js
var providersJS string

//go:embed flow.js
var flowJS string

//go:embed skins/*.html
var skinFiles embed.FS

type Host struct {
	URL, Origin, Token string
	server             *http.Server
}
type boot struct {
	Style       catalog.Style       `json:"style"`
	Sources     []sources.Provider  `json:"sources"`
	Skin        string              `json:"skin"`
	Token       string              `json:"token"`
	Durations   []int               `json:"durations"`
	Preferences json.RawMessage     `json:"preferences"`
	Flow        demoflow.Collection `json:"flow"`
	Browser     bool                `json:"browser,omitempty"`
	MediaRoot   string              `json:"mediaRoot,omitempty"`
}

const policy = "default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src data: 'self' https://i.ytimg.com; font-src data:; frame-src 'self' about:; connect-src 'none'; media-src 'none'; form-action 'none'; base-uri 'none'; object-src 'none'; frame-ancestors 'none'"

func Open(theme catalog.Theme, pref json.RawMessage) (*Host, error) {
	return open(theme, pref, nil)
}

// OpenBrowser activates the offline browser transport for the known demo files.
// It never opens a platform connection and is not used by the Android app host.
func OpenBrowser(theme catalog.Theme, resources fs.FS) (*Host, error) {
	return open(theme, nil, resources)
}
func open(theme catalog.Theme, pref json.RawMessage, resources fs.FS) (*Host, error) {
	skin, err := skinFiles.ReadFile("skins/" + string(theme.Key) + ".html")
	if err != nil {
		return nil, fmt.Errorf("missing built-in skin %q: %w", theme.Key, err)
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(b)
	seconds := make([]int, 0, len(theme.Tracks))
	for _, t := range theme.Tracks {
		seconds = append(seconds, t.Seconds)
	}
	path := "/interlude/" + token
	demo := demoflow.All()
	if code, err := qr.Encode("interlude-demo:offline-approval", qr.M); err == nil {
		demo.QR = "data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG())
	}
	cfg := boot{Style: theme.Key, Skin: string(skin), Sources: sources.Providers(), Token: token, Durations: seconds, Preferences: pref, Flow: demo}
	if resources != nil {
		cfg.Browser = true
		cfg.MediaRoot = path + "/demo-audio/"
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	page := strings.Replace(html, "</title>", "</title><script>window.__INTERLUDE__="+string(raw)+";</script><style>"+css+"</style>", 1)
	page = strings.Replace(page, "</body>", "<script>"+nativeJS+"</script><script>"+providersJS+"</script><script>"+flowJS+"</script></body>", 1)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	host := l.Addr().String()
	server := &http.Server{ReadHeaderTimeout: 4 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 8 << 10}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.URL.RawQuery != "" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if resources != nil && strings.HasPrefix(r.URL.Path, cfg.MediaRoot) {
			id := strings.TrimPrefix(r.URL.Path, cfg.MediaRoot)
			song, ok := demoflow.Lookup(id)
			if !ok {
				http.NotFound(w, r)
				return
			}
			if _, err := fs.Stat(resources, song.Asset); err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "audio/mpeg")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			http.ServeFileFS(w, r, resources, song.Asset)
			return
		}
		if r.URL.Path != path {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		csp := policy
		if resources != nil {
			csp = strings.Replace(csp, "media-src 'none'", "media-src 'self'", 1)
		}
		w.Header().Set("Content-Security-Policy", csp)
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
