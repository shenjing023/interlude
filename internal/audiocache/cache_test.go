package audiocache

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLRUEvictionAndPersistence(t *testing.T) {
	dir := t.TempDir()
	// Limit to 100 bytes so 3x 40-byte tracks trigger LRU eviction.
	c, err := Open(dir, 100)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if _, err := c.Put("r:netease:1", "mp3", bytes.NewReader(bytes.Repeat([]byte("a"), 40)), ""); err != nil {
		t.Fatalf("Put 1: %v", err)
	}
	if _, err := c.Put("r:netease:2", "mp3", bytes.NewReader(bytes.Repeat([]byte("b"), 40)), ""); err != nil {
		t.Fatalf("Put 2: %v", err)
	}
	// Touch track 1 so track 2 becomes the least-recently-used tail.
	if _, ok := c.Path("r:netease:1"); !ok {
		t.Fatalf("expected track 1 in cache")
	}
	// Adding track 3 (40 bytes) brings total to 120 > 100 -> track 2 must be evicted.
	if _, err := c.Put("r:netease:3", "flac", bytes.NewReader(bytes.Repeat([]byte("c"), 40)), "r:netease:3"); err != nil {
		t.Fatalf("Put 3: %v", err)
	}

	if _, ok := c.Path("r:netease:2"); ok {
		t.Fatalf("expected least-recently-used track 2 to be evicted")
	}
	p1, ok1 := c.Path("r:netease:1")
	p3, ok3 := c.Path("r:netease:3")
	if !ok1 || !ok3 {
		t.Fatalf("expected tracks 1 and 3 to remain cached: ok1=%v ok3=%v", ok1, ok3)
	}
	if !strings.HasSuffix(p3, ".flac") {
		t.Fatalf("expected .flac suffix, got %s", p3)
	}
	if _, err := os.Stat(p1); err != nil {
		t.Fatalf("expected cached file on disk: %v", err)
	}

	count, total := c.Stats()
	if count != 2 || total != 80 {
		t.Fatalf("expected count=2 total=80, got count=%d total=%d", count, total)
	}

	// Re-open from disk to verify persistence.
	c2, err := Open(dir, 100)
	if err != nil {
		t.Fatalf("re-Open: %v", err)
	}
	if _, ok := c2.Path("r:netease:1"); !ok {
		t.Fatalf("expected track 1 persisted across restart")
	}
	if err := c2.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if count, total := c2.Stats(); count != 0 || total != 0 {
		t.Fatalf("expected empty cache after Clear, got count=%d total=%d", count, total)
	}
}

func TestDownloadAndCacheHit(t *testing.T) {
	dir := t.TempDir()
	c, err := Open(dir, DefaultMaxBytes)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	hits := 0
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			hits++
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("fake-mp3-audio-payload")),
				Header:     make(http.Header),
			}, nil
		}),
	}
	p1, err := c.Download(context.Background(), client, "r:netease:502", "https://example.invalid/502.mp3", "mp3", "")
	if err != nil || p1 == "" {
		t.Fatalf("Download 1: path=%q err=%v", p1, err)
	}
	p2, err := c.Download(context.Background(), client, "r:netease:502", "https://example.invalid/502.mp3", "mp3", "")
	if err != nil || p2 != p1 {
		t.Fatalf("Download 2: path=%q err=%v", p2, err)
	}
	if hits != 1 {
		t.Fatalf("expected 1 network fetch (second call hits cache), got %d", hits)
	}
	if !c.Has("r:netease:502") || c.Has("r:netease:missing") {
		t.Fatal("Has() returned unexpected cache membership")
	}
}

func TestClearInvalidatesInFlightDownloadAndWrite(t *testing.T) {
	dir := t.TempDir()
	c, err := Open(dir, 1024)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			pr, pw := io.Pipe()
			go func() {
				defer pw.Close()
				_, _ = pw.Write([]byte("part1"))
				close(started)
				<-release
				_, _ = pw.Write([]byte("part2"))
			}()
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       pr,
				Header:     make(http.Header),
			}, nil
		}),
	}

	done := make(chan error, 1)
	go func() {
		_, dlErr := c.Download(context.Background(), client, "r:netease:777", "https://example.invalid/777.mp3", "mp3", "")
		done <- dlErr
	}()

	<-started
	if err := c.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	close(release)

	if err := <-done; err == nil {
		t.Fatal("expected in-flight download to fail after Clear")
	}
	if c.Has("r:netease:777") {
		t.Fatal("cache must not grow back after in-flight download finishes post-Clear")
	}
	if count, total := c.Stats(); count != 0 || total != 0 {
		t.Fatalf("expected empty cache and no leftover temp files, got count=%d total=%d", count, total)
	}
}

func TestPutEnforcesLimitDuringCopyAndStatsCountsTempFiles(t *testing.T) {
	dir := t.TempDir()
	c, err := Open(dir, 64)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	big := bytes.NewReader(bytes.Repeat([]byte("x"), 4096))
	if _, err := c.Put("r:netease:big", "mp3", big, ""); err == nil {
		t.Fatal("expected oversized Put to fail")
	}
	if read := 4096 - big.Len(); read > 128 {
		t.Fatalf("Put should stop reading near maxBytes+1, read %d bytes", read)
	}

	tmpPath := dir + string(os.PathSeparator) + "orphan.123.tmp"
	if err := os.WriteFile(tmpPath, bytes.Repeat([]byte("z"), 32), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, total := c.Stats(); total != 32 {
		t.Fatalf("expected Stats to include 32-byte temp file, got %d", total)
	}
	if err := c.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, total := c.Stats(); total != 0 {
		t.Fatalf("expected Clear to remove temp files, got total=%d", total)
	}
}

func BenchmarkCacheHas(b *testing.B) {
	c, err := Open(b.TempDir(), DefaultMaxBytes)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := c.Put("r:netease:1", "mp3", bytes.NewReader([]byte("payload")), ""); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !c.Has("r:netease:1") {
			b.Fatal("expected cache hit")
		}
	}
}
