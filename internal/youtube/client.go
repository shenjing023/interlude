package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://www.youtube.com"
	webUA          = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	visionOSUA     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15"
	androidVRUA    = "com.google.android.apps.youtube.vr.oculus/1.65.10 (Linux; U; Android 12L; eureka-user Build/SQ3A.220605.009.A1) gzip"
	iosUA          = "com.google.ios.youtube/20.10.4 (iPhone16,2; U; CPU iOS 18_3_2 like Mac OS X;)"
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
	http    *http.Client
	baseURL string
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
		baseURL: defaultBaseURL,
	}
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
	body, err := c.postJSON(ctx, "/youtubei/v1/search?prettyPrint=false", payload, webUA, "1", "2.20250101.00.00")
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
	name          string
	clientID      string
	clientVersion string
	ua            string
	client        map[string]any
}

// playerProfiles tries token-free InnerTube clients in order of reliability.
// VISIONOS avoids the 60s ANDROID_VR cap introduced in Aug 2026.
var playerProfiles = []innerTubeProfile{
	{
		name:          "VISIONOS",
		clientID:      "101",
		clientVersion: "1.02",
		ua:            visionOSUA,
		client: map[string]any{
			"clientName":    "VISIONOS",
			"clientVersion": "1.02",
			"userAgent":     visionOSUA,
			"deviceMake":    "Apple",
			"deviceModel":   "RealityDevice17,1",
			"osName":        "visionOS",
			"osVersion":     "1.3.21O771",
			"hl":            "zh-CN",
			"gl":            "US",
		},
	},
	{
		name:          "ANDROID_VR",
		clientID:      "28",
		clientVersion: "1.65.10",
		ua:            androidVRUA,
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
		name:          "IOS",
		clientID:      "5",
		clientVersion: "20.10.4",
		ua:            iosUA,
		client: map[string]any{
			"clientName":    "IOS",
			"clientVersion": "20.10.4",
			"deviceMake":    "Apple",
			"deviceModel":   "iPhone16,2",
			"osName":        "iPhone",
			"osVersion":     "18.3.2.22D82",
			"hl":            "zh-CN",
			"gl":            "US",
		},
	},
}

// AudioURL resolves a YouTube video ID into a direct audio stream URL.
func (c *Client) AudioURL(ctx context.Context, videoID string) (Stream, error) {
	videoID = strings.TrimSpace(videoID)
	if videoID == "" {
		return Stream{}, errors.New("无效的 YouTube 视频 ID")
	}
	reasons := make([]string, 0, len(playerProfiles))
	for _, prof := range playerProfiles {
		st, err := c.fetchPlayer(ctx, videoID, prof)
		if err == nil && st.URL != "" {
			return st, nil
		}
		if err != nil {
			reasons = append(reasons, prof.name+": "+err.Error())
		} else {
			reasons = append(reasons, prof.name+": 未返回音频地址")
		}
	}
	if len(reasons) > 0 {
		return Stream{}, fmt.Errorf("暂时无法获取该 YouTube 音频流（%s）", strings.Join(reasons, "；"))
	}
	return Stream{}, errors.New("暂时无法获取该 YouTube 音频流")
}

type streamFormat struct {
	URL              string `json:"url"`
	MimeType         string `json:"mimeType"`
	Bitrate          int    `json:"bitrate"`
	ApproxDurationMs string `json:"approxDurationMs"`
}

func (c *Client) fetchPlayer(ctx context.Context, videoID string, prof innerTubeProfile) (Stream, error) {
	payload := map[string]any{
		"context": map[string]any{
			"client": prof.client,
		},
		"videoId":        videoID,
		"contentCheckOk": true,
		"racyCheckOk":    true,
	}
	body, err := c.postJSON(ctx, "/youtubei/v1/player?prettyPrint=false", payload, prof.ua, prof.clientID, prof.clientVersion)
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
		if res.PlayabilityStatus.Reason != "" {
			return Stream{}, fmt.Errorf("YouTube 无法播放：%s", res.PlayabilityStatus.Reason)
		}
		return Stream{}, fmt.Errorf("YouTube 无法播放（%s）", res.PlayabilityStatus.Status)
	}

	dur, _ := strconv.Atoi(res.VideoDetails.LengthSeconds)
	bestURL, bestExt, quality, approxDur := pickBestAudio(res.StreamingData.AdaptiveFormats, true)
	if bestURL == "" {
		bestURL, bestExt, quality, approxDur = pickBestAudio(res.StreamingData.Formats, false)
	}
	if dur <= 0 && approxDur > 0 {
		dur = approxDur
	}
	if bestURL == "" {
		return Stream{}, errors.New("未找到可用的 YouTube 音频流")
	}
	return Stream{
		URL:      bestURL,
		Ext:      bestExt,
		Quality:  quality,
		Duration: dur,
		Headers: map[string]string{
			"User-Agent": prof.ua,
			"Origin":     defaultBaseURL,
			"Referer":    defaultBaseURL + "/",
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
		case strings.HasPrefix(mime, "audio/webm"):
			ext = "webm"
			// Opus delivers higher perceptual quality at the same bitrate and is natively supported on Android.
			score += (1 << 28) + 32000
		case strings.HasPrefix(mime, "audio/mp4"):
			ext = "m4a"
			score += 1 << 28
		case strings.HasPrefix(mime, "video/mp4"):
			ext = "mp4"
			score += 1 << 27
		default:
			ext = "mp4"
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

func (c *Client) postJSON(ctx context.Context, endpoint string, payload any, ua, clientID, clientVersion string) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Origin", defaultBaseURL)
	req.Header.Set("Referer", defaultBaseURL+"/")
	if clientID != "" {
		req.Header.Set("X-YouTube-Client-Name", clientID)
	}
	if clientVersion != "" {
		req.Header.Set("X-YouTube-Client-Version", clientVersion)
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
		for _, child := range v {
			walkVideoRenderers(child, fn)
		}
	}
}

func extractText(node any) string {
	m, ok := node.(map[string]any)
	if !ok {
		return ""
	}
	if s, ok := m["simpleText"].(string); ok && s != "" {
		return s
	}
	if runs, ok := m["runs"].([]any); ok {
		var b strings.Builder
		for _, r := range runs {
			if rm, ok := r.(map[string]any); ok {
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
