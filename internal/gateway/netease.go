package gateway

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/shenjing023/interlude/internal/sources"
)

var sessionID = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
var urlInText = regexp.MustCompile(`https?://[^\s'"<>()\\]+`)
var ansi = regexp.MustCompile("\x1b" + `\[[;?0-9]*[ -/]*[@-~]`)
var errSignedOut = errors.New("NetEase account is not authorized")

// CLI integrates the official Open Platform client. Configure only developer
// credentials on the server; never sign in in the seed environment. Every
// login gets a private HOME and receives only the developer credential file.
type CLI struct {
	Root        string
	Bin         string
	Credentials []byte
}

func (c CLI) dir(id string) string {
	if !sessionID.MatchString(id) || c.Root == "" {
		return ""
	}
	return filepath.Join(c.Root, id)
}
func (c CLI) command(ctx context.Context, dir string, argv ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, c.Bin, argv...)
	cmd.Dir = dir
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "LANG=C.UTF-8", "LC_ALL=C.UTF-8", "TERM=dumb", "NO_COLOR=1", "CI=1",
		"HOME=" + dir, "XDG_CONFIG_HOME=" + filepath.Join(dir, ".config"),
		"XDG_CACHE_HOME=" + filepath.Join(dir, ".cache"), "TMPDIR=" + filepath.Join(dir, "tmp"),
	}
	return cmd
}
func (c CLI) Login(ctx context.Context, id string, announce func(string)) error {
	dir := c.dir(id)
	if dir == "" || c.Bin == "" || len(c.Credentials) == 0 {
		return errors.New("网易云 CLI 未配置")
	}
	p := filepath.Join(dir, ".config", "ncm-cli")
	if err := os.MkdirAll(p, 0700); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "tmp"), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(p, "credentials.enc.json"), c.Credentials, 0600); err != nil {
		return err
	}
	// Official documentation uses --background to emit the approval URL without
	// requiring a terminal. The per-session HOME prevents account crossover.
	cmd := c.command(ctx, dir, "login", "--background")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 4096), 64<<10)
	seen := false
	for sc.Scan() {
		u := findAuthURL(sc.Text())
		if u != "" && !seen {
			announce(u)
			seen = true
		}
	}
	err = cmd.Wait()
	if err != nil || sc.Err() != nil || !seen {
		return errors.New("网易云没有返回可校验的授权二维码")
	}
	// login --background can return before the user's phone scans it. Check the
	// official local authorization state, never infer success from an exit code.
	timer := time.NewTicker(4 * time.Second)
	defer timer.Stop()
	for {
		check, cancel := context.WithTimeout(ctx, 7*time.Second)
		b, e := c.read(check, dir, "login", "--check")
		cancel()
		if e == nil && signedIn(b) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
}
func (c CLI) Forget(id string) {
	if dir := c.dir(id); dir != "" {
		_ = os.RemoveAll(dir)
	}
}

func (c CLI) Fetch(ctx context.Context, id string, m sources.Call) (sources.Reply, error) {
	dir := c.dir(id)
	if dir == "" {
		return sources.Reply{}, errSignedOut
	}
	if _, err := os.Stat(dir); err != nil {
		return sources.Reply{}, errSignedOut
	}
	call := func(kind string, args ...string) ([]map[string]any, error) {
		argv := append(append([]string(nil), args...), "--userInput=间奏：打开网易云音乐"+kind)
		data, err := c.read(ctx, dir, argv...)
		if signedOut(data) {
			return nil, errSignedOut
		}
		if err != nil {
			return nil, errors.New("网易云读取失败，请检查授权或稍后重试")
		}
		return records(data, kind)
	}
	var out sources.Reply
	switch m.Action {
	case "netease-my":
		created, err := call("歌单", "playlist", "created")
		if err != nil {
			return out, err
		}
		saved, err := call("歌单", "playlist", "collected")
		if err != nil {
			return out, err
		}
		out.Playlists = playlists(append(created, saved...))
	case "netease-recommend":
		items, err := call("歌单", "playlist", "radar")
		if err != nil {
			return out, err
		}
		out.Playlists = playlists(items)
	case "netease-daily":
		items, err := call("歌曲", "recommend", "daily")
		if err != nil {
			return out, err
		}
		out.Tracks = tracks(items)
	case "netease-playlist":
		if !providerID.MatchString(m.ID) {
			return out, errors.New("歌单编号无效")
		}
		items, err := call("歌曲", "playlist", "tracks", "--playlistId="+m.ID)
		if err != nil {
			return out, err
		}
		out.Tracks = tracks(items)
	case sources.SearchNetEaseAction:
		q, err := sources.Query(m.Query)
		if err != nil {
			return out, err
		}
		items, err := call("歌曲", "search", "song", "--keyword="+q)
		if err != nil {
			return out, err
		}
		out.Tracks = tracks(items)
	default:
		return out, errors.New("不支持此网易云操作")
	}
	return out, nil
}

func (c CLI) read(ctx context.Context, dir string, argv ...string) ([]byte, error) {
	cmd := c.command(ctx, dir, argv...)
	out := &bounded{n: 650 << 10}
	cmd.Stdout = out
	// Some official errors are emitted on stderr, but they are never logged or
	// returned verbatim to users: they may contain provider details.
	cmd.Stderr = out
	err := cmd.Run()
	return out.buf.Bytes(), err
}

type bounded struct {
	buf bytes.Buffer
	n   int
}

func (b *bounded) Write(p []byte) (int, error) {
	n := min(len(p), b.n)
	_, _ = b.buf.Write(p[:n])
	b.n -= n
	return len(p), nil
}

var normalText = regexp.MustCompile(`[\x00-\x08\x0B\x0C\x0E-\x1F\x7F]`)

func findAuthURL(line string) string {
	line = strings.ReplaceAll(ansi.ReplaceAllString(line, ""), "\\/", "/")
	for _, u := range urlInText.FindAllString(line, -1) {
		u = strings.TrimRight(u, ".,;，。；；")
		if sources.ValidAuthURL(u) {
			return u
		}
	}
	return ""
}
func signedOut(b []byte) bool {
	s := strings.ToLower(ansi.ReplaceAllString(string(b), ""))
	return strings.Contains(s, "未登录") || strings.Contains(s, "需要先登录") || strings.Contains(s, "请先登录") || strings.Contains(s, "未授权") || strings.Contains(s, "token expired") || strings.Contains(s, "not logged in")
}
func signedIn(b []byte) bool {
	if signedOut(b) {
		return false
	}
	s := strings.ToLower(ansi.ReplaceAllString(string(b), ""))
	if strings.Contains(s, "已登录") || strings.Contains(s, "logged in") {
		return true
	}
	return regexp.MustCompile(`"(loggedin|isloggedin)"\s*:\s*true`).MatchString(s)
}

func records(b []byte, kind string) ([]map[string]any, error) {
	s := ansi.ReplaceAllString(string(b), "")
	for i, ch := range s {
		if ch != '[' && ch != '{' {
			continue
		}
		var v any
		dec := json.NewDecoder(strings.NewReader(s[i:]))
		dec.UseNumber()
		if dec.Decode(&v) != nil {
			continue
		}
		if rows, ok := findRecords(v, kind, 0); ok {
			return rows, nil
		}
	}
	return nil, errors.New("网易云官方 CLI 响应无法识别；请确认已安装受支持的版本")
}

func findRecords(v any, kind string, depth int) ([]map[string]any, bool) {
	if depth > 5 {
		return nil, false
	}
	switch rows := v.(type) {
	case []any:
		if len(rows) == 0 {
			return []map[string]any{}, true
		}
		out := make([]map[string]any, 0, min(len(rows), 150))
		for _, x := range rows {
			m, ok := x.(map[string]any)
			if !ok {
				continue
			}
			if id(m) != "" && str(m, "name", "title", "playlistName", "songName") != "" {
				out = append(out, m)
			}
			if len(out) >= 150 {
				break
			}
		}
		if len(out) > 0 {
			return out, true
		}
	case map[string]any:
		keys := []string{"data", "result", "items", "list", "records"}
		if kind == "歌单" {
			keys = append([]string{"playlists", "playlist", "recommendPlaylists", "radarPlaylists", "createdPlaylists", "collectedPlaylists"}, keys...)
		}
		if kind == "歌曲" {
			keys = append([]string{"songs", "tracks", "dailySongs", "recommendSongs", "songList"}, keys...)
		}
		for _, k := range keys {
			if y, ok := rows[k]; ok {
				if a, ok := findRecords(y, kind, depth+1); ok {
					return a, true
				}
			}
		}
	}
	return nil, false
}
func str(m map[string]any, keys ...string) string {
	for _, k := range keys {
		var s string
		switch v := m[k].(type) {
		case string:
			s = v
		case json.Number:
			s = string(v)
		}
		s = strings.TrimSpace(normalText.ReplaceAllString(s, ""))
		if x := []rune(s); len(x) > 160 {
			s = string(x[:160])
		}
		if s != "" {
			return s
		}
	}
	return ""
}

func id(m map[string]any) string {
	v := str(m, "encryptedId", "encryptedID", "playlistId", "songId", "id", "originalId")
	if providerID.MatchString(v) {
		return v
	}
	return ""
}
func number(m map[string]any, keys ...string) int {
	v, _ := strconv.Atoi(str(m, keys...))
	return max(v, 0)
}
func playlists(in []map[string]any) []sources.Playlist {
	p := make([]sources.Playlist, 0, len(in))
	seen := map[string]bool{}
	for _, x := range in {
		key := id(x)
		if seen[key] || key == "" {
			continue
		}
		seen[key] = true
		p = append(p, sources.Playlist{ID: key, OriginalID: str(x, "originalId"), Name: str(x, "name", "title", "playlistName"), Subtitle: str(x, "description", "subtitle"), Count: number(x, "trackCount", "songCount", "count")})
	}
	return p
}
func tracks(in []map[string]any) []sources.Track {
	s := make([]sources.Track, 0, len(in))
	for _, x := range in {
		if id(x) == "" {
			continue
		}
		artists := str(x, "artist", "artistName")
		if artists == "" {
			for _, key := range []string{"artists", "ar"} {
				switch ar := x[key].(type) {
				case string:
					artists = ar
				case []any:
					var names []string
					for _, item := range ar {
						if row, ok := item.(map[string]any); ok {
							if v := str(row, "name"); v != "" {
								names = append(names, v)
							}
						}
					}
					artists = strings.Join(names, " / ")
				}
				if artists != "" {
					break
				}
			}
		}
		d := number(x, "duration", "durationMs", "dt")
		s = append(s, sources.Track{ID: id(x), OriginalID: str(x, "originalId"), Title: str(x, "name", "title", "songName"), Artist: artists, Album: str(x, "albumName", "album"), Duration: d})
	}
	return s
}

var _ io.Writer = (*bounded)(nil)
