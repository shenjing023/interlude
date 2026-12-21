package youtube

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL    = "https://www.youtube.com"
	defaultAPIBaseURL = "https://youtubei.googleapis.com"
	webUA             = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	visionOSUA        = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15"
	androidVRUA       = "com.google.android.apps.youtube.vr.oculus/1.65.10 (Linux; U; Android 12L; eureka-user Build/SQ3A.220605.009.A1) gzip"
	iosUA             = "com.google.ios.youtube/21.03.2 (iPhone16,2; U; CPU iOS 18_7_2 like Mac OS X;)"
	androidUA         = "com.google.android.youtube/20.10.38 (Linux; U; Android 15) gzip"
	cpnAlphabet       = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_"
)

// Track represents a playable YouTube audio candidate from search.
type Track struct {
	VideoID  string
	Title    string
	Author   string
	CoverURL string
	Duration int
}

// Stream holds a resolved YouTube direct audio stream URL.
type Stream struct {
	URL      string
	Ext      string
	Quality  string
	Duration int
	Headers  map[string]string
}

// Client talks directly to YouTube's public InnerTube endpoints.
type Client struct {
	http       *http.Client
	baseURL    string
	apiBaseURL string

	visitorMu      sync.Mutex
	visitorData    string
	visitorExpires time.Time
}

// NewClient constructs a YouTube InnerTube client.
func NewClient() *Client {
	return &Client{
		http: &http.Client{
			Timeout: 8 * time.Second,
			Transport: &http.Transport{
				Proxy:               http.ProxyFromEnvironment,
				DialContext:         (&net.Dialer{Timeout: 6 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
				ForceAttemptHTTP2:   true,
				MaxIdleConns:        24,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		baseURL:    defaultBaseURL,
		apiBaseURL: defaultAPIBaseURL,
	}
}

func (c *Client) playerBaseURL(useAPIHost bool) string {
	// Respect test server overrides when baseURL is replaced in unit tests.
	if c.baseURL != defaultBaseURL && c.apiBaseURL == defaultAPIBaseURL {
		return c.baseURL
	}
	if useAPIHost && c.apiBaseURL != "" {
		return c.apiBaseURL
	}
	return c.baseURL
}

// SearchAudio searches YouTube videos via InnerTube WEB search.
func (c *Client) SearchAudio(ctx context.Context, query string, limit int) ([]Track, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("请输入搜索关键词")
	}
	if limit <= 0 {
		limit = 20
	}
	payload := map[string]any{
		"context": map[string]any{
			"client": map[string]any{
				"clientName":    "WEB",
				"clientVersion": "2.20250101.00.00",
				"hl":            "zh-CN",
				"gl":            "US",
			},
		},
		"query":  query,
		"params": "EgIQAQ%3D%3D", // Videos only
	}
	body, err := c.postJSON(ctx, c.baseURL, "/youtubei/v1/search?prettyPrint=false", payload, webUA, "1", "2.20250101.00.00", "", true)
	if err != nil {
		return nil, err
	}
	var root any
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, errors.New("无法解析 YouTube 搜索结果")
	}
	out := make([]Track, 0, limit)
	seen := make(map[string]struct{}, limit)
	walkVideoRenderers(root, func(vr map[string]any) {
		if len(out) >= limit {
			return
		}
		vid, _ := vr["videoId"].(string)
		vid = strings.TrimSpace(vid)
		if vid == "" {
			return
		}
		if _, dup := seen[vid]; dup {
			return
		}
		dur := parseDuration(extractText(vr["lengthText"]))
		// Skip livestreams (no length) and Shorts (< 30s).
		if dur < 30 {
			return
		}
		title := strings.TrimSpace(extractText(vr["title"]))
		if title == "" {
			return
		}
		author := strings.TrimSpace(extractText(vr["ownerText"]))
		if author == "" {
			author = strings.TrimSpace(extractText(vr["longBylineText"]))
		}
		seen[vid] = struct{}{}
		out = append(out, Track{
			VideoID:  vid,
			Title:    title,
			Author:   author,
			CoverURL: extractThumbnailURL(vr["thumbnail"], vid),
			Duration: dur,
		})
	})
	return out, nil
}

func extractThumbnailURL(raw any, vid string) string {
	if m, ok := raw.(map[string]any); ok {
		if thumbs, ok := m["thumbnails"].([]any); ok {
			for i := len(thumbs) - 1; i >= 0; i-- {
				if tm, ok := thumbs[i].(map[string]any); ok {
					if u, ok := tm["url"].(string); ok {
						u = strings.TrimSpace(u)
						if strings.HasPrefix(u, "//") {
							return "https:" + u
						}
						if strings.HasPrefix(u, "http://") {
							return "https://" + strings.TrimPrefix(u, "http://")
						}
						if u != "" {
							return u
						}
					}
				}
			}
		}
	}
	if vid != "" {
		return "https://i.ytimg.com/vi/" + vid + "/hqdefault.jpg"
	}
	return ""
}

type innerTubeProfile struct {
	name              string
	clientID          string
	clientVersion     string
	ua                string
	useAPIHost        bool
	useVisitorData    bool
	useCPN            bool
	preferProgressive bool
	client            map[string]any
}

// playerProfiles tries token-free InnerTube clients in order of reliability.
// VISIONOS avoids the 60s ANDROID_VR cap; ANDROID progressive (itag 18) acts as a
// final fallback when rare clients hit LOGIN_REQUIRED or adaptive streams are gated.
var playerProfiles = []innerTubeProfile{
	{
		name:           "VISIONOS",
		clientID:       "101",
		clientVersion:  "1.02",
		ua:             visionOSUA,
		useAPIHost:     false,
		useVisitorData: true,
		useCPN:         true,
		client: map[string]any{
			"clientName":    "VISIONOS",
			"clientVersion": "1.02",
			"deviceMake":    "Apple",
			"deviceModel":   "RealityDevice17,1",
			"osName":        "visionOS",
			"osVersion":     "1.3.21O771",
			"hl":            "zh-CN",
			"gl":            "US",
		},
	},
	{
		name:           "IOS",
		clientID:       "5",
		clientVersion:  "21.03.2",
		ua:             iosUA,
		useAPIHost:     false,
		useVisitorData: true,
		useCPN:         true,
		client: map[string]any{
			"clientName":    "IOS",
			"clientVersion": "21.03.2",
			"deviceMake":    "Apple",
			"deviceModel":   "iPhone16,2",
			"osName":        "iPhone",
			"osVersion":     "18.7.2.22H124",
			"hl":            "zh-CN",
			"gl":            "US",
		},
	},
	{
		name:           "ANDROID_VR",
		clientID:       "28",
		clientVersion:  "1.65.10",
		ua:             androidVRUA,
		useAPIHost:     false,
		useVisitorData: true,
		client: map[string]any{
			"clientName":        "ANDROID_VR",
			"clientVersion":     "1.65.10",
			"deviceMake":        "Oculus",
			"deviceModel":       "Quest 3",
			"androidSdkVersion": 32,
			"osName":            "Android",
			"osVersion":         "12L",
			"hl":                "zh-CN",
			"gl":                "US",
		},
	},
	{
		name:              "ANDROID",
		clientID:          "3",
		clientVersion:     "20.10.38",
		ua:                androidUA,
		useAPIHost:        false,
		useVisitorData:    true,
		preferProgressive: true,
		client: map[string]any{
			"clientName":        "ANDROID",
			"clientVersion":     "20.10.38",
			"androidSdkVersion": 35,
			"osName":            "Android",
			"osVersion":         "15",
			"hl":                "zh-CN",
			"gl":                "US",
		},
	},
	{
		name:           "TV_EMBED",
		clientID:       "85",
		clientVersion:  "2.0",
		ua:             webUA,
		useAPIHost:     false,
		useVisitorData: true,
		client: map[string]any{
			"clientName":    "TVHTML5_SIMPLY_EMBEDDED_PLAYER",
			"clientVersion": "2.0",
			"hl":            "zh-CN",
			"gl":            "US",
		},
	},
}

func generateCPN() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "interlude0000001"
	}
	out := make([]byte, 16)
	for i, v := range b {
		out[i] = cpnAlphabet[int(v)%len(cpnAlphabet)]
	}
	return string(out)
}

func appendQueryParam(rawURL, key, val string) string {
	if rawURL == "" || key == "" || val == "" || strings.Contains(rawURL, key+"=") {
		return rawURL
	}
	sep := "?"
	if strings.Contains(rawURL, "?") {
		sep = "&"
	}
	return rawURL + sep + key + "=" + val
}

func (c *Client) getVisitorData(ctx context.Context, prof innerTubeProfile) string {
	c.visitorMu.Lock()
	if c.visitorData != "" && time.Now().Before(c.visitorExpires) {
		vd := c.visitorData
		c.visitorMu.Unlock()
		return vd
	}
	c.visitorMu.Unlock()

	payload := map[string]any{
		"context": map[string]any{
			"client": prof.client,
		},
	}
	vdCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	body, err := c.postJSON(vdCtx, c.playerBaseURL(prof.useAPIHost), "/youtubei/v1/visitor_id?prettyPrint=false", payload, prof.ua, prof.clientID, prof.clientVersion, "", false)
	if err != nil {
		return ""
	}
	var res struct {
		ResponseContext struct {
			VisitorData string `json:"visitorData"`
		} `json:"responseContext"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return ""
	}
	vd := strings.TrimSpace(res.ResponseContext.VisitorData)
	if vd == "" {
		return ""
	}
	c.visitorMu.Lock()
	c.visitorData = vd
	c.visitorExpires = time.Now().Add(12 * time.Hour)
	c.visitorMu.Unlock()
	return vd
}

func isBotCheckError(msg string) bool {
	low := strings.ToLower(msg)
	return strings.Contains(low, "not a bot") ||
		strings.Contains(low, "sign in to confirm") ||
		strings.Contains(low, "login_required") ||
		strings.Contains(msg, "自动程序") ||
		strings.Contains(msg, "机器人") ||
		strings.Contains(msg, "登录以确认")
}

func (c *Client) clearVisitorData() {
	c.visitorMu.Lock()
	c.visitorData = ""
	c.visitorExpires = time.Time{}
	c.visitorMu.Unlock()
}

// AudioURL resolves a YouTube video ID into a direct audio stream URL.
func (c *Client) AudioURL(ctx context.Context, videoID string) (Stream, error) {
	videoID = strings.TrimSpace(videoID)
	if videoID == "" {
		return Stream{}, errors.New("无效的 YouTube 视频 ID")
	}
	reasons := make([]string, 0, len(playerProfiles))
	firstReason := ""
	botBlocked := false
	for _, prof := range playerProfiles {
		st, err := c.fetchPlayer(ctx, videoID, prof)
		if err == nil && st.URL != "" {
			return st, nil
		}
		if err != nil {
			msg := err.Error()
			if firstReason == "" {
				firstReason = msg
			}
			if isBotCheckError(msg) {
				botBlocked = true
				c.clearVisitorData()
			}
			reasons = append(reasons, prof.name+": "+msg)
		} else {
			reasons = append(reasons, prof.name+": 未返回音频地址")
		}
	}
	if botBlocked {
		return Stream{}, fmt.Errorf("YouTube 人机验证拦截，请切换代理节点后重试（%s）", strings.Join(reasons, "；"))
	}
	if firstReason != "" {
		return Stream{}, fmt.Errorf("YouTube 无法播放：%s（%s）", firstReason, strings.Join(reasons, "；"))
	}
	return Stream{}, errors.New("暂时无法获取该 YouTube 音频流")
}

type streamAudioTrack struct {
	AudioIsDefault bool   `json:"audioIsDefault"`
	DisplayName    string `json:"displayName"`
}

type streamFormat struct {
	URL              string            `json:"url"`
	MimeType         string            `json:"mimeType"`
	Bitrate          int               `json:"bitrate"`
	ApproxDurationMs string            `json:"approxDurationMs"`
	AudioTrack       *streamAudioTrack `json:"audioTrack,omitempty"`
}

func (c *Client) fetchPlayer(ctx context.Context, videoID string, prof innerTubeProfile) (Stream, error) {
	clientMap := make(map[string]any, len(prof.client)+1)
	for k, v := range prof.client {
		clientMap[k] = v
	}
	visitorData := ""
	if prof.useVisitorData {
		visitorData = c.getVisitorData(ctx, prof)
		if visitorData != "" {
			clientMap["visitorData"] = visitorData
		}
	}
	cpn := ""
	ctxMap := map[string]any{
		"client": clientMap,
	}
	if prof.name == "TV_EMBED" {
		ctxMap["thirdParty"] = map[string]any{"embedUrl": defaultBaseURL + "/"}
	}
	payload := map[string]any{
		"context":        ctxMap,
		"videoId":        videoID,
		"contentCheckOk": true,
		"racyCheckOk":    true,
	}
	if prof.useCPN {
		cpn = generateCPN()
		payload["cpn"] = cpn
	}
	body, err := c.postJSON(ctx, c.playerBaseURL(prof.useAPIHost), "/youtubei/v1/player?prettyPrint=false", payload, prof.ua, prof.clientID, prof.clientVersion, visitorData, false)
	if err != nil {
		return Stream{}, err
	}
	var res struct {
		PlayabilityStatus struct {
			Status string `json:"status"`
			Reason string `json:"reason"`
		} `json:"playabilityStatus"`
		VideoDetails struct {
			LengthSeconds string `json:"lengthSeconds"`
		} `json:"videoDetails"`
		StreamingData struct {
			Formats         []streamFormat `json:"formats"`
			AdaptiveFormats []streamFormat `json:"adaptiveFormats"`
		} `json:"streamingData"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return Stream{}, errors.New("无法解析 YouTube 播放信息")
	}
	if res.PlayabilityStatus.Status != "" && res.PlayabilityStatus.Status != "OK" {
		reason := strings.TrimSpace(res.PlayabilityStatus.Reason)
		if reason != "" {
			return Stream{}, fmt.Errorf("%s [%s]", reason, res.PlayabilityStatus.Status)
		}
		return Stream{}, fmt.Errorf("%s", res.PlayabilityStatus.Status)
	}

	dur, _ := strconv.Atoi(res.VideoDetails.LengthSeconds)
	var bestURL, bestExt, quality string
	var approxDur int
	if prof.preferProgressive {
		bestURL, bestExt, quality, approxDur = pickBestAudio(res.StreamingData.Formats, false)
		if bestURL == "" {
			bestURL, bestExt, quality, approxDur = pickBestAudio(res.StreamingData.AdaptiveFormats, true)
		}
	} else {
		bestURL, bestExt, quality, approxDur = pickBestAudio(res.StreamingData.AdaptiveFormats, true)
		if bestURL == "" {
			bestURL, bestExt, quality, approxDur = pickBestAudio(res.StreamingData.Formats, false)
		}
	}
	if dur <= 0 && approxDur > 0 {
		dur = approxDur
	}
	if bestURL == "" {
		return Stream{}, errors.New("未找到可用的 YouTube 音频流")
	}
	if cpn != "" {
		bestURL = appendQueryParam(bestURL, "cpn", cpn)
	}
	return Stream{
		URL:      bestURL,
		Ext:      bestExt,
		Quality:  quality,
		Duration: dur,
		Headers: map[string]string{
			"User-Agent": prof.ua,
		},
	}, nil
}

func pickBestAudio(formats []streamFormat, audioOnly bool) (bestURL, bestExt, quality string, dur int) {
	bestScore := -1
	bestBitrate := 0
	for _, f := range formats {
		u := strings.TrimSpace(f.URL)
		mime := strings.ToLower(f.MimeType)
		if u == "" {
			continue
		}
		if audioOnly && !strings.HasPrefix(mime, "audio/") {
			continue
		}
		score := f.Bitrate
		ext := "m4a"
		switch {
		case strings.HasPrefix(mime, "audio/mp4"):
			ext = "m4a"
			// AAC/M4A is universally playable across Android, Windows, and Apple native players.
			score += (1 << 28) + 64000
		case strings.HasPrefix(mime, "audio/webm"):
			ext = "webm"
			score += 1 << 28
		case strings.HasPrefix(mime, "video/mp4"):
			ext = "mp4"
			score += 1 << 27
		default:
			ext = "mp4"
		}
		if f.AudioTrack == nil || f.AudioTrack.AudioIsDefault || strings.Contains(strings.ToLower(f.AudioTrack.DisplayName), "original") {
			score += 1 << 26
		}
		if score > bestScore {
			bestScore = score
			bestURL = u
			bestExt = ext
			bestBitrate = f.Bitrate
			if ms, err := strconv.Atoi(f.ApproxDurationMs); err == nil && ms > 0 {
				dur = ms / 1000
			}
		}
	}
	if bestBitrate > 0 {
		kbps := bestBitrate / 1000
		if bestExt == "webm" {
			quality = fmt.Sprintf("Opus %dk", kbps)
		} else if bestExt == "m4a" {
			quality = fmt.Sprintf("AAC %dk", kbps)
		}
	}
	return bestURL, bestExt, quality, dur
}

func (c *Client) postJSON(ctx context.Context, baseURL, endpoint string, payload any, ua, clientID, clientVersion, visitorData string, webOrigin bool) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", ua)
	if webOrigin {
		req.Header.Set("Origin", defaultBaseURL)
		req.Header.Set("Referer", defaultBaseURL+"/")
	}
	if clientID != "" {
		req.Header.Set("X-YouTube-Client-Name", clientID)
	}
	if clientVersion != "" {
		req.Header.Set("X-YouTube-Client-Version", clientVersion)
	}
	if visitorData != "" {
		req.Header.Set("X-Goog-Visitor-Id", visitorData)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接 YouTube 失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("YouTube 返回异常（HTTP %d）", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 6<<20))
}

func walkVideoRenderers(node any, fn func(map[string]any)) {
	switch v := node.(type) {
	case map[string]any:
		if vr, ok := v["videoRenderer"].(map[string]any); ok {
			fn(vr)
			return
		}
		for _, child := range v {
			walkVideoRenderers(child, fn)
		}
	case []any:
		for _, item := range v {
			walkVideoRenderers(item, fn)
		}
	}
}

func extractText(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	if s, ok := m["simpleText"].(string); ok {
		return s
	}
	if runs, ok := m["runs"].([]any); ok {
		var b strings.Builder
		for _, item := range runs {
			if rm, ok := item.(map[string]any); ok {
				if t, ok := rm["text"].(string); ok {
					b.WriteString(t)
				}
			}
		}
		return b.String()
	}
	return ""
}

func parseDuration(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	parts := strings.Split(raw, ":")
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
