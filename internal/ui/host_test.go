package ui

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/shenjing023/interlude/internal/catalog"
)

func TestOnlyPrivateLoopbackUIIsExposed(t *testing.T) {
	m, _ := catalog.ThemeFor(catalog.Moon)
	h, err := Open(m, []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if !strings.HasPrefix(h.Origin, "http://127.0.0.1:") || len(h.Token) != 48 {
		t.Fatal("invalid loopback origin or token")
	}
	r, err := http.Get(h.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	b, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode != 200 || !strings.Contains(string(b), "\"style\":\"moon\"") || !strings.Contains(r.Header.Get("Content-Security-Policy"), "connect-src 'none'") {
		t.Fatal("missing pinned bootstrap or policy")
	}
	bad, err := http.Get(h.Origin + "/interlude/not-the-token")
	if err != nil {
		t.Fatal(err)
	}
	defer bad.Body.Close()
	if bad.StatusCode != 404 {
		t.Fatalf("wrong token: %d", bad.StatusCode)
	}
	p, err := http.Post(h.URL, "text/plain", strings.NewReader("do not accept arbitrary input"))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Body.Close()
	if p.StatusCode != 405 {
		t.Fatal("unexpected endpoint accepted writes")
	}
}

func TestEachCatalogThemeHasItsOwnRenderer(t *testing.T) {
	for _, theme := range catalog.All() {
		t.Run(string(theme.Key), func(t *testing.T) {
			b, err := skinFiles.ReadFile("skins/" + string(theme.Key) + ".html")
			if err != nil {
				t.Fatal(err)
			}
			body := string(b)
			if !strings.Contains(body, "window.shiyinHost={id:\""+string(theme.Key)+"\"") ||
				!strings.Contains(body, "window.shiyinHost.setTrackSlot=") {
				t.Fatal("skin does not expose the renderer contract")
			}
		})
	}
}
