package audiocache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// DefaultMaxBytes is the default disk cache limit (2 GB).
const DefaultMaxBytes int64 = 2 << 30

// Entry records a single cached audio file for LRU tracking.
type Entry struct {
	Key      string `json:"key"`
	File     string `json:"file"`
	Size     int64  `json:"size"`
	LastUsed int64  `json:"last_used"`
}

const lruPersistInterval = 30 * time.Second

var downloadClient = &http.Client{
	Timeout: 5 * time.Minute,
	Transport: &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 8,
		IdleConnTimeout:     90 * time.Second,
	},
}

// ErrCleared is returned when a write or download is invalidated by Clear.
var ErrCleared = errors.New("音频缓存已清空")

// Cache stores downloaded online audio files on disk with LRU eviction.
type Cache struct {
	mu          sync.RWMutex
	dir         string
	maxBytes    int64
	entries     map[string]Entry
	inFlight    map[string]bool
	generation  uint64
	clearCtx    context.Context
	clearCancel context.CancelFunc
	lastTick    int64
	lastFlush   time.Time
}

// Open initializes a disk audio cache in dir with the given byte limit.
// Passing dir == "" returns a disabled no-op cache.
func Open(dir string, maxBytes int64) (*Cache, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	clearCtx, clearCancel := context.WithCancel(context.Background())
	c := &Cache{
		dir:         strings.TrimSpace(dir),
		maxBytes:    maxBytes,
		entries:     map[string]Entry{},
		inFlight:    map[string]bool{},
		generation:  1,
		clearCtx:    clearCtx,
		clearCancel: clearCancel,
	}
	if c.dir == "" {
		return c, nil
	}
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return nil, err
	}
	c.cleanupTempFiles()
	c.loadIndex()
	c.evictLocked("")
	_ = c.saveIndexLocked()
	return c, nil
}

// MaxBytes returns the configured byte limit.
func (c *Cache) MaxBytes() int64 {
	if c == nil {
		return DefaultMaxBytes
	}
	return c.maxBytes
}

// Has performs an O(1) in-memory check for whether key is cached without any
// disk I/O or index writes. Use this for UI badge rendering.
func (c *Cache) Has(key string) bool {
	if c == nil || c.dir == "" || key == "" {
		return false
	}
	c.mu.RLock()
	e, ok := c.entries[key]
	c.mu.RUnlock()
	return ok && e.File != ""
}

// Path looks up key in the cache. On hit, it updates the LRU timestamp and
// returns the local file path. Index persistence is throttled to avoid disk
// write storms on repeated lookups.
func (c *Cache) Path(key string) (string, bool) {
	if c == nil || c.dir == "" || key == "" {
		return "", false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok || e.File == "" {
		return "", false
	}
	full := filepath.Join(c.dir, e.File)
	info, err := os.Stat(full)
	if err != nil || info.IsDir() || info.Size() == 0 {
		delete(c.entries, key)
		_ = os.Remove(full)
		_ = c.saveIndexLocked()
		return "", false
	}
	e.Size = info.Size()
	e.LastUsed = c.nextTickLocked()
	c.entries[key] = e
	if time.Since(c.lastFlush) >= lruPersistInterval {
		_ = c.saveIndexLocked()
	}
	return full, true
}

// Put writes r into the cache under key and evicts least-recently-used entries
// until total size is within maxBytes. keepKey (if non-empty) is spared from
// eviction when possible.
func (c *Cache) Put(key, ext string, r io.Reader, keepKey string) (string, error) {
	if c == nil || c.dir == "" || key == "" {
		return "", nil
	}
	c.mu.RLock()
	gen := c.generation
	c.mu.RUnlock()
	return c.putWithGen(key, ext, r, keepKey, gen)
}

func (c *Cache) putWithGen(key, ext string, r io.Reader, keepKey string, gen uint64) (string, error) {
	if c == nil || c.dir == "" || key == "" {
		return "", nil
	}
	cleanExt := normalizeExt(ext)
	tmpName := fmt.Sprintf("%s.%d.tmp", sanitizeKey(key), time.Now().UnixNano())
	tmpPath := filepath.Join(c.dir, tmpName)
	f, err := os.Create(tmpPath)
	if err != nil {
		return "", err
	}
	// Enforce the byte cap while copying so oversized streams cannot exhaust disk space.
	n, copyErr := io.Copy(f, io.LimitReader(r, c.maxBytes+1))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return "", copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return "", closeErr
	}
	if n <= 0 {
		_ = os.Remove(tmpPath)
		return "", errors.New("音频文件为空")
	}
	if n > c.maxBytes {
		_ = os.Remove(tmpPath)
		return "", errors.New("单首音频超过缓存上限")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.generation != gen {
		_ = os.Remove(tmpPath)
		return "", ErrCleared
	}

	finalName := sanitizeKey(key) + cleanExt
	finalPath := filepath.Join(c.dir, finalName)
	if prev, ok := c.entries[key]; ok && prev.File != "" && prev.File != finalName {
		_ = os.Remove(filepath.Join(c.dir, prev.File))
	}
	_ = os.Remove(finalPath)
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}
	c.entries[key] = Entry{
		Key:      key,
		File:     finalName,
		Size:     n,
		LastUsed: c.nextTickLocked(),
	}
	c.evictLocked(keepKey)
	_ = c.saveIndexLocked()
	return finalPath, nil
}

// Download fetches rawURL and stores it in the cache under key.
// Concurrent downloads for the same key are deduplicated.
func (c *Cache) Download(ctx context.Context, client *http.Client, key, rawURL, ext, keepKey string) (string, error) {
	return c.DownloadWithHeaders(ctx, client, key, rawURL, ext, keepKey, nil)
}

// DownloadWithHeaders fetches rawURL with optional custom HTTP headers and
// stores it in the cache under key.
func (c *Cache) DownloadWithHeaders(ctx context.Context, client *http.Client, key, rawURL, ext, keepKey string, headers map[string]string) (string, error) {
	if c == nil || c.dir == "" || key == "" || strings.TrimSpace(rawURL) == "" {
		return "", nil
	}
	if p, ok := c.Path(key); ok {
		return p, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	c.mu.Lock()
	if c.inFlight[key] {
		c.mu.Unlock()
		return "", nil
	}
	c.inFlight[key] = true
	gen := c.generation
	clearCtx := c.clearCtx
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.inFlight, key)
		c.mu.Unlock()
	}()

	dlCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stopClearWatch := context.AfterFunc(clearCtx, cancel)
	defer stopClearWatch()

	if client == nil {
		client = downloadClient
	}
	req, err := http.NewRequestWithContext(dlCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	for k, v := range headers {
		if strings.TrimSpace(k) != "" && v != "" {
			req.Header.Set(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		if clearCtx.Err() != nil {
			return "", ErrCleared
		}
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载音频失败（HTTP %d）", resp.StatusCode)
	}
	return c.putWithGen(key, ext, resp.Body, keepKey, gen)
}

// Stats returns the number of cached tracks and total disk usage in bytes
// (including any in-progress temporary files in the cache directory).
func (c *Cache) Stats() (count int, totalBytes int64) {
	if c == nil || c.dir == "" {
		return 0, 0
	}
	c.mu.RLock()
	for _, e := range c.entries {
		count++
		totalBytes += e.Size
	}
	dir := c.dir
	c.mu.RUnlock()

	if items, err := os.ReadDir(dir); err == nil {
		for _, item := range items {
			if !item.IsDir() && strings.HasSuffix(item.Name(), ".tmp") && item.Name() != "index.json.tmp" {
				if info, err := item.Info(); err == nil {
					totalBytes += info.Size()
				}
			}
		}
	}
	return count, totalBytes
}

// Delete removes a single cached audio file by key from disk and the LRU index.
func (c *Cache) Delete(key string) error {
	if c == nil || c.dir == "" || key == "" {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return nil
	}
	if e.File != "" {
		_ = os.Remove(filepath.Join(c.dir, e.File))
	}
	delete(c.entries, key)
	return c.saveIndexLocked()
}

// Clear removes all cached audio files, cancels/invalidates in-flight writes,
// cleans temporary files, and resets the LRU index.
func (c *Cache) Clear() error {
	if c == nil || c.dir == "" {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.generation++
	if c.clearCancel != nil {
		c.clearCancel()
	}
	c.clearCtx, c.clearCancel = context.WithCancel(context.Background())
	for _, e := range c.entries {
		if e.File != "" {
			_ = os.Remove(filepath.Join(c.dir, e.File))
		}
	}
	c.entries = map[string]Entry{}
	c.cleanupTempFiles()
	return c.saveIndexLocked()
}

func (c *Cache) nextTickLocked() int64 {
	now := time.Now().UnixNano()
	if now <= c.lastTick {
		now = c.lastTick + 1
	}
	c.lastTick = now
	return now
}

func (c *Cache) evictLocked(keepKey string) {
	var total int64
	list := make([]Entry, 0, len(c.entries))
	for _, e := range c.entries {
		total += e.Size
		list = append(list, e)
	}
	if total <= c.maxBytes {
		return
	}
	// Oldest (least recently used) first.
	slices.SortFunc(list, func(a, b Entry) int {
		if a.LastUsed < b.LastUsed {
			return -1
		}
		if a.LastUsed > b.LastUsed {
			return 1
		}
		return strings.Compare(a.Key, b.Key)
	})
	for _, e := range list {
		if total <= c.maxBytes {
			break
		}
		if keepKey != "" && e.Key == keepKey {
			continue
		}
		_ = os.Remove(filepath.Join(c.dir, e.File))
		delete(c.entries, e.Key)
		total -= e.Size
	}
	// If still over limit because keepKey itself exceeded space with remaining items, evict keepKey too.
	if total > c.maxBytes && keepKey != "" {
		if e, ok := c.entries[keepKey]; ok {
			_ = os.Remove(filepath.Join(c.dir, e.File))
			delete(c.entries, keepKey)
		}
	}
}

func (c *Cache) indexPath() string {
	return filepath.Join(c.dir, "index.json")
}

func (c *Cache) loadIndex() {
	raw, err := os.ReadFile(c.indexPath())
	if err != nil {
		return
	}
	var list []Entry
	if err := json.Unmarshal(raw, &list); err != nil {
		return
	}
	for _, e := range list {
		if e.Key == "" || e.File == "" {
			continue
		}
		info, err := os.Stat(filepath.Join(c.dir, e.File))
		if err != nil || info.IsDir() || info.Size() == 0 {
			continue
		}
		e.Size = info.Size()
		if e.LastUsed > c.lastTick {
			c.lastTick = e.LastUsed
		}
		c.entries[e.Key] = e
	}
}

func (c *Cache) saveIndexLocked() error {
	if c.dir == "" {
		return nil
	}
	list := make([]Entry, 0, len(c.entries))
	for _, e := range c.entries {
		list = append(list, e)
	}
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	tmp := c.indexPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	_ = os.Remove(c.indexPath())
	if err := os.Rename(tmp, c.indexPath()); err != nil {
		return err
	}
	c.lastFlush = time.Now()
	return nil
}

func (c *Cache) cleanupTempFiles() {
	items, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	for _, item := range items {
		if !item.IsDir() && strings.HasSuffix(item.Name(), ".tmp") {
			_ = os.Remove(filepath.Join(c.dir, item.Name()))
		}
	}
}

func sanitizeKey(key string) string {
	var b strings.Builder
	b.Grow(len(key))
	for _, r := range key {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "track"
	}
	return b.String()
}

func normalizeExt(ext string) string {
	e := strings.ToLower(strings.TrimSpace(ext))
	e = strings.TrimPrefix(e, ".")
	switch e {
	case "mp3", "flac", "m4a", "aac", "ogg", "wav", "opus", "webm":
		return "." + e
	default:
		return ".mp3"
	}
}
