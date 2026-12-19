package bilibili

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL = "https://api.bilibili.com"
	defaultUA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	defaultReferer = "https://www.bilibili.com/"
)

var mixinKeyEncTab = []int{
	46, 47, 18, 2, 53, 8, 23, 32, 15, 50, 10, 31, 58, 3, 45, 35,
	27, 43, 5, 49, 33, 9, 42, 19, 29, 28, 14, 39, 12, 38, 41, 13,
	37, 48, 7, 16, 24, 55, 40, 61, 26, 17, 0, 1, 60, 51, 30, 4,
	22, 25, 54, 21, 56, 59, 6, 63, 57, 62, 11, 36, 20, 34, 44, 52,
}

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

// Track represents a playable Bilibili audio entry from search.
type Track struct {
	BVID     string
	Title    string
	Author   string
	CoverURL string
	Duration int
}

// Stream holds a resolved Bilibili DASH audio stream URL and required headers.
type Stream struct {
	URL      string
	Ext      string
	Quality  string
	Duration int
	Headers  map[string]string
}

// Client talks directly to Bilibili's public web APIs with WBI signing.
type Client struct {
	http    *http.Client
	baseURL string

	mu         sync.Mutex
	buvid3     string
	mixinKey   string
	wbiExpires time.Time
}

// NewClient constructs a Bilibili client with sensible timeouts.
func NewClient() *Client {
	return &Client{
		http: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				Proxy:               http.ProxyFromEnvironment,
				DialContext:         (&net.Dialer{Timeout: 6 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
				ForceAttemptHTTP2:   true,
				MaxIdleConns:        24,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		baseURL: defaultBaseURL,
	}
}

// StreamHeaders returns the HTTP headers required by Bilibili CDN nodes.
func StreamHeaders() map[string]string {
	return map[string]string{
		"Referer":    defaultReferer,
		"User-Agent": defaultUA,
	}
}

// SearchAudio searches Bilibili videos and returns audio-oriented candidates.
func (c *Client) SearchAudio(ctx context.Context, query string, limit int) ([]Track, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("请输入搜索关键词")
	}
	if limit <= 0 {
		limit = 20
	}
	pageSize := limit
	if pageSize < 25 {
		pageSize = 25
	}
	params := map[string]string{
		"search_type": "video",
		"keyword":     query,
		"page":        "1",
		"page_size":   strconv.Itoa(pageSize),
	}
	body, err := c.getWBI(ctx, "/x/web-interface/wbi/search/type", params)
	if err != nil {
		return nil, err
	}
	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Result []struct {
				BVID     string `json:"bvid"`
				Title    string `json:"title"`
				Author   string `json:"author"`
				Pic      string `json:"pic"`
				Duration string `json:"duration"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("无法解析 B 站搜索结果")
	}
	if res.Code != 0 {
		if res.Message != "" {
			return nil, fmt.Errorf("B 站搜索失败：%s", res.Message)
		}
		return nil, fmt.Errorf("B 站搜索失败（code=%d）", res.Code)
	}
	out := make([]Track, 0, min(limit, len(res.Data.Result)))
	seen := make(map[string]struct{}, len(res.Data.Result))
	for _, item := range res.Data.Result {
		bvid := strings.TrimSpace(item.BVID)
		if bvid == "" {
			continue
		}
		if _, dup := seen[bvid]; dup {
			continue
		}
		dur := parseDuration(item.Duration)
		// Soft-filter very short clips (< 30s) when duration is present.
		if dur > 0 && dur < 30 {
			continue
		}
		title := cleanTitle(item.Title)
		if title == "" {
			continue
		}
		seen[bvid] = struct{}{}
		out = append(out, Track{
			BVID:     bvid,
			Title:    title,
			Author:   strings.TrimSpace(html.UnescapeString(item.Author)),
			CoverURL: normalizePicURL(item.Pic),
			Duration: dur,
		})
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func normalizePicURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ""
	}
	if strings.HasPrefix(u, "//") {
		return "https:" + u
	}
	if strings.HasPrefix(u, "http://") {
		return "https://" + strings.TrimPrefix(u, "http://")
	}
	return u
}

// AudioURL resolves a Bilibili BV ID into a playable DASH audio stream.
func (c *Client) AudioURL(ctx context.Context, bvid string) (Stream, error) {
	bvid = strings.TrimSpace(bvid)
	if bvid == "" {
		return Stream{}, errors.New("无效的 B 站视频 ID")
	}
	viewBody, err := c.getRaw(ctx, "/x/web-interface/view?bvid="+url.QueryEscape(bvid))
	if err != nil {
		return Stream{}, err
	}
	var viewRes struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			CID      int64 `json:"cid"`
			Duration int   `json:"duration"`
		} `json:"data"`
	}
	if err := json.Unmarshal(viewBody, &viewRes); err != nil {
		return Stream{}, errors.New("无法解析 B 站视频信息")
	}
	if viewRes.Code != 0 || viewRes.Data.CID == 0 {
		if viewRes.Message != "" {
			return Stream{}, fmt.Errorf("无法获取 B 站音频信息：%s", viewRes.Message)
		}
		return Stream{}, errors.New("无法获取 B 站音频信息")
	}

	playBody, err := c.getWBI(ctx, "/x/player/wbi/playurl", map[string]string{
		"bvid":  bvid,
		"cid":   strconv.FormatInt(viewRes.Data.CID, 10),
		"fnval": "4048",
		"fnver": "0",
		"fourk": "1",
	})
	if err != nil {
		return Stream{}, err
	}
	type dashAudioTrack struct {
		ID        int      `json:"id"`
		BaseURL   string   `json:"baseUrl"`
		BaseURL2  string   `json:"base_url"`
		BackupURL []string `json:"backupUrl"`
		Bandwidth int      `json:"bandwidth"`
		Codecs    string   `json:"codecs"`
	}
	var playRes struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Timelength int `json:"timelength"`
			Dash       struct {
				Audio []dashAudioTrack `json:"audio"`
				Flac  *struct {
					Display bool            `json:"display"`
					Audio   *dashAudioTrack `json:"audio"`
				} `json:"flac"`
			} `json:"dash"`
			DURL []struct {
				URL string `json:"url"`
			} `json:"durl"`
		} `json:"data"`
	}
	if err := json.Unmarshal(playBody, &playRes); err != nil {
		return Stream{}, errors.New("无法解析 B 站音频流")
	}
	if playRes.Code != 0 {
		if playRes.Message != "" {
			return Stream{}, fmt.Errorf("获取 B 站音频流失败：%s", playRes.Message)
		}
		return Stream{}, fmt.Errorf("获取 B 站音频流失败（code=%d）", playRes.Code)
	}

	dur := viewRes.Data.Duration
	if dur <= 0 && playRes.Data.Timelength > 0 {
		dur = playRes.Data.Timelength / 1000
	}

	isPCDN := func(raw string) bool {
		low := strings.ToLower(raw)
		return strings.Contains(low, ".mcdn.bilivideo.") || strings.Contains(low, ".szbdyd.com") || strings.Contains(low, "pcdn")
	}
	pickTrackURL := func(a dashAudioTrack) string {
		cands := make([]string, 0, 2+len(a.BackupURL))
		if u := strings.TrimSpace(a.BaseURL); u != "" {
			cands = append(cands, u)
		}
		if u := strings.TrimSpace(a.BaseURL2); u != "" {
			cands = append(cands, u)
		}
		for _, bu := range a.BackupURL {
			if u := strings.TrimSpace(bu); u != "" {
				cands = append(cands, u)
			}
		}
		// Prefer official CDN (upos) nodes over PCDN/mcdn nodes, which frequently stall or reject concurrent connections.
		for _, u := range cands {
			if !isPCDN(u) {
				return u
			}
		}
		if len(cands) > 0 {
			return cands[0]
		}
		return ""
	}

	// Prefer Hi-Res FLAC stream when available.
	if playRes.Data.Dash.Flac != nil && playRes.Data.Dash.Flac.Audio != nil {
		if flacURL := pickTrackURL(*playRes.Data.Dash.Flac.Audio); flacURL != "" {
			return Stream{
				URL:      flacURL,
				Ext:      "flac",
				Quality:  "Hi-Res",
				Duration: dur,
				Headers:  StreamHeaders(),
			}, nil
		}
	}

	var bestURL string
	bestScore := -1
	bestBW := 0
	for _, a := range playRes.Data.Dash.Audio {
		u := pickTrackURL(a)
		if u == "" {
			continue
		}
		// Prefer AAC (mp4a) for universal Android/desktop decoding, then highest bandwidth.
		score := a.Bandwidth
		if strings.HasPrefix(strings.ToLower(a.Codecs), "mp4a") {
			score += 1 << 28
		}
		if score > bestScore {
			bestScore = score
			bestURL = u
			bestBW = a.Bandwidth
		}
	}
	if bestURL == "" && len(playRes.Data.DURL) > 0 {
		bestURL = strings.TrimSpace(playRes.Data.DURL[0].URL)
	}
	if bestURL == "" {
		return Stream{}, errors.New("该 B 站稿件暂无可用音频流")
	}
	quality := ""
	if bestBW >= 160000 {
		quality = "192k AAC"
	} else if bestBW >= 100000 {
		quality = "128k AAC"
	}
	return Stream{
		URL:      bestURL,
		Ext:      "m4a",
		Quality:  quality,
		Duration: dur,
		Headers:  StreamHeaders(),
	}, nil
}

func (c *Client) ensureSession(ctx context.Context) (buvid3, mixinKey string, err error) {
	c.mu.Lock()
	b3 := c.buvid3
	mk := c.mixinKey
	exp := c.wbiExpires
	c.mu.Unlock()

	if b3 == "" {
		if spiBody, spiErr := c.getRawNoCookie(ctx, "/x/frontend/finger/spi"); spiErr == nil {
			var spi struct {
				Data struct {
					B3 string `json:"b_3"`
				} `json:"data"`
			}
			if json.Unmarshal(spiBody, &spi) == nil && spi.Data.B3 != "" {
				b3 = spi.Data.B3
			}
		}
	}

	if mk == "" || time.Now().After(exp) {
		navBody, navErr := c.getRawWithCookie(ctx, "/x/web-interface/nav", b3)
		if navErr != nil {
			return "", "", navErr
		}
		var nav struct {
			Data struct {
				WbiImg struct {
					ImgURL string `json:"img_url"`
					SubURL string `json:"sub_url"`
				} `json:"wbi_img"`
			} `json:"data"`
		}
		if err := json.Unmarshal(navBody, &nav); err != nil {
			return "", "", errors.New("无法解析 B 站签名密钥")
		}
		imgKey := extractWBIKey(nav.Data.WbiImg.ImgURL)
		subKey := extractWBIKey(nav.Data.WbiImg.SubURL)
		mk = computeMixinKey(imgKey + subKey)
		if mk == "" {
			return "", "", errors.New("获取 B 站签名密钥失败")
		}
		exp = time.Now().Add(2 * time.Hour)
	}

	c.mu.Lock()
	if b3 != "" {
		c.buvid3 = b3
	}
	c.mixinKey = mk
	c.wbiExpires = exp
	c.mu.Unlock()
	return b3, mk, nil
}

func (c *Client) getWBI(ctx context.Context, endpoint string, params map[string]string) ([]byte, error) {
	b3, mk, err := c.ensureSession(ctx)
	if err != nil {
		return nil, err
	}
	signed := signWBI(params, mk, time.Now().Unix())
	return c.getRawWithCookie(ctx, endpoint+"?"+signed, b3)
}

func (c *Client) getRaw(ctx context.Context, pathAndQuery string) ([]byte, error) {
	c.mu.Lock()
	b3 := c.buvid3
	c.mu.Unlock()
	return c.getRawWithCookie(ctx, pathAndQuery, b3)
}

func (c *Client) getRawNoCookie(ctx context.Context, pathAndQuery string) ([]byte, error) {
	return c.getRawWithCookie(ctx, pathAndQuery, "")
}

func (c *Client) getRawWithCookie(ctx context.Context, pathAndQuery, buvid3 string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+pathAndQuery, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultUA)
	req.Header.Set("Referer", defaultReferer)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	if buvid3 != "" {
		req.Header.Set("Cookie", "buvid3="+buvid3)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接 B 站失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("B 站返回异常（HTTP %d）", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

func extractWBIKey(raw string) string {
	base := path.Base(strings.TrimSpace(raw))
	if dot := strings.LastIndex(base, "."); dot > 0 {
		return base[:dot]
	}
	return base
}

func computeMixinKey(orig string) string {
	if len(orig) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(32)
	for _, idx := range mixinKeyEncTab {
		if idx < len(orig) {
			b.WriteByte(orig[idx])
			if b.Len() == 32 {
				break
			}
		}
	}
	return b.String()
}

func signWBI(params map[string]string, mixinKey string, wts int64) string {
	merged := make(map[string]string, len(params)+1)
	keys := make([]string, 0, len(params)+1)
	for k, v := range params {
		merged[k] = sanitizeWBIValue(v)
		keys = append(keys, k)
	}
	merged["wts"] = strconv.FormatInt(wts, 10)
	keys = append(keys, "wts")
	sort.Strings(keys)

	var q strings.Builder
	for i, k := range keys {
		if i > 0 {
			q.WriteByte('&')
		}
		q.WriteString(url.QueryEscape(k))
		q.WriteByte('=')
		q.WriteString(strings.ReplaceAll(url.QueryEscape(merged[k]), "+", "%20"))
	}
	sum := md5.Sum([]byte(q.String() + mixinKey))
	q.WriteString("&w_rid=")
	q.WriteString(hex.EncodeToString(sum[:]))
	return q.String()
}

func sanitizeWBIValue(v string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '!', '\'', '(', ')', '*':
			return -1
		default:
			return r
		}
	}, v)
}

func cleanTitle(raw string) string {
	s := htmlTagRe.ReplaceAllString(raw, "")
	return strings.TrimSpace(html.UnescapeString(s))
}

func parseDuration(raw string) int {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0
	}
	total := 0
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 0 {
			return 0
		}
		total = total*60 + n
	}
	return total
}
