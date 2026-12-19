package netease

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL      = "https://music.163.com"
	defaultInterfaceURL = "https://interface.music.163.com"
	defaultUserAgent    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	defaultAppVer       = "2.10.13"
	maxPlaylistTracks   = 200
	songDetailBatchSize = 200
)

// Session holds the minimal NetEase Cloud Music credentials persisted locally.
type Session struct {
	MusicU   string `json:"musicU"`
	CSRF     string `json:"csrf,omitempty"`
	UserID   int64  `json:"userId,omitempty"`
	Nickname string `json:"nickname,omitempty"`
	VIPType  int    `json:"vipType,omitempty"`
}

// Valid reports whether the session has a usable MUSIC_U credential.
func (s Session) Valid() bool {
	return strings.TrimSpace(s.MusicU) != ""
}

// QRStatus represents the polling outcome of a QR login session.
type QRStatus struct {
	Code     int
	Status   string // "waiting", "scanned", "connected", "expired"
	Nickname string
	Message  string
	Session  Session
}

// AccountInfo describes the authenticated NetEase user profile.
type AccountInfo struct {
	UserID   int64
	Nickname string
	VIPType  int
}

// Playlist describes a NetEase playlist summary.
type Playlist struct {
	ID          string
	Name        string
	Subtitle    string
	CoverURL    string
	PlayCount   int64
	TrackCount  int
	Creator     string
	Subscribed  bool
	SpecialType int
}

// IntelligenceTrack represents an item returned by NetEase Heartbeat Mode.
type IntelligenceTrack struct {
	Track
	Recommended bool
}

// Track describes a NetEase track item.
type Track struct {
	ID          string
	Title       string
	Artist      string
	Album       string
	CoverURL    string
	Duration    int // seconds
	Fee         int // 0=free, 1=VIP, 4=paid album, 8=free low-quality
	VIP         bool
	Unavailable bool // true when privilege st < 0 (no copyright / greyed out)
}

// StreamURL describes a resolved playable audio URL for a NetEase track.
type StreamURL struct {
	URL      string
	Level    string
	Type     string
	Bitrate  int // bps
	Duration int // seconds
	Trial    bool
}

// PlaylistDetail holds a playlist's metadata and resolved tracks.
type PlaylistDetail struct {
	ID         string
	Name       string
	CoverURL   string
	TrackCount int
	Truncated  bool
	TrackIDs   []int64
	Tracks     []Track
}

func normalizeCoverURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ""
	}
	if strings.HasPrefix(u, "http://") {
		u = "https://" + strings.TrimPrefix(u, "http://")
	}
	if !strings.Contains(u, "?") {
		u += "?param=300y300"
	}
	return u
}

// Client talks directly to NetEase Cloud Music HTTP endpoints without a gateway.
type Client struct {
	BaseURL      string
	InterfaceURL string
	HTTP         *http.Client
}

// NewClient creates a direct NetEase client with sensible timeouts.
var defaultPooledHTTP = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 12,
		IdleConnTimeout:     90 * time.Second,
	},
}

func NewClient() *Client {
	return &Client{
		BaseURL:      defaultBaseURL,
		InterfaceURL: defaultInterfaceURL,
		HTTP:         defaultPooledHTTP,
	}
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTP != nil {
		return c.HTTP
	}
	return defaultPooledHTTP
}

func (c *Client) baseURL() string {
	if c != nil && strings.TrimSpace(c.BaseURL) != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return defaultBaseURL
}

func (c *Client) interfaceURL() string {
	if c != nil && strings.TrimSpace(c.InterfaceURL) != "" {
		return strings.TrimRight(c.InterfaceURL, "/")
	}
	return defaultInterfaceURL
}

func cookieHeader(sess Session) string {
	parts := []string{"os=pc", "appver=" + defaultAppVer}
	if u := strings.TrimSpace(sess.MusicU); u != "" {
		parts = append(parts, "MUSIC_U="+u)
	}
	if csrf := strings.TrimSpace(sess.CSRF); csrf != "" {
		parts = append(parts, "__csrf="+csrf)
	}
	return strings.Join(parts, "; ")
}

func (c *Client) postForm(ctx context.Context, endpoint string, form url.Values, sess Session) ([]byte, []*http.Cookie, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Referer", "https://music.163.com/")
	req.Header.Set("Origin", "https://music.163.com")
	req.Header.Set("Cookie", cookieHeader(sess))

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("无法连接网易云音乐：%w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, nil, fmt.Errorf("读取网易云响应失败：%w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.Cookies(), fmt.Errorf("网易云返回状态 %d", resp.StatusCode)
	}
	return body, resp.Cookies(), nil
}

func (c *Client) postWEAPI(ctx context.Context, path string, payload map[string]any, sess Session) ([]byte, []*http.Cookie, error) {
	if payload == nil {
		payload = map[string]any{}
	}
	if sess.CSRF != "" {
		payload["csrf_token"] = sess.CSRF
	}
	params, encSecKey, err := EncryptWEAPI(payload)
	if err != nil {
		return nil, nil, err
	}
	form := url.Values{}
	form.Set("params", params)
	form.Set("encSecKey", encSecKey)

	endpoint := c.baseURL() + path
	if sess.CSRF != "" {
		sep := "?"
		if strings.Contains(endpoint, "?") {
			sep = "&"
		}
		endpoint += sep + "csrf_token=" + url.QueryEscape(sess.CSRF)
	}
	return c.postForm(ctx, endpoint, form, sess)
}

// QRCreateKey requests a new desktop QR login key (type=3) from interface.music.163.com.
func (c *Client) QRCreateKey(ctx context.Context) (key, qrURL string, err error) {
	form := url.Values{}
	form.Set("type", "3")
	body, _, err := c.postForm(ctx, c.interfaceURL()+"/api/login/qrcode/unikey", form, Session{})
	if err != nil {
		return "", "", err
	}
	var res struct {
		Code    int    `json:"code"`
		Unikey  string `json:"unikey"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return "", "", errors.New("无法解析网易云二维码响应")
	}
	if res.Code == -462 || res.Code == 8821 {
		return "", "", errors.New("网易云触发登录风控，请关闭代理后重试")
	}
	if res.Code != 200 || strings.TrimSpace(res.Unikey) == "" {
		if res.Message != "" {
			return "", "", errors.New(res.Message)
		}
		return "", "", fmt.Errorf("获取二维码失败（code=%d）", res.Code)
	}
	key = strings.TrimSpace(res.Unikey)
	qrURL = "https://music.163.com/login?codekey=" + url.QueryEscape(key)
	return key, qrURL, nil
}

// QRCheck polls the QR login status and extracts MUSIC_U and __csrf upon code 803.
func (c *Client) QRCheck(ctx context.Context, key string) (QRStatus, error) {
	if strings.TrimSpace(key) == "" {
		return QRStatus{}, errors.New("二维码已失效，请重新获取")
	}
	form := url.Values{}
	form.Set("type", "3")
	form.Set("key", strings.TrimSpace(key))
	body, cookies, err := c.postForm(ctx, c.interfaceURL()+"/api/login/qrcode/client/login", form, Session{})
	if err != nil {
		return QRStatus{}, err
	}
	var res struct {
		Code     int    `json:"code"`
		Message  string `json:"message"`
		Nickname string `json:"nickname"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return QRStatus{}, errors.New("无法解析网易云扫码状态")
	}
	out := QRStatus{
		Code:     res.Code,
		Nickname: strings.TrimSpace(res.Nickname),
		Message:  strings.TrimSpace(res.Message),
	}
	switch res.Code {
	case 800:
		out.Status = "expired"
		return out, nil
	case 801:
		out.Status = "waiting"
		return out, nil
	case 802:
		out.Status = "scanned"
		return out, nil
	case 803:
		sess := extractSessionCookies(cookies)
		if !sess.Valid() {
			return QRStatus{}, errors.New("网易云已确认登录，但未返回登录凭证")
		}
		out.Status = "connected"
		out.Session = sess
		return out, nil
	case -462, 8821:
		return QRStatus{}, errors.New("网易云触发登录风控，请关闭代理后重试")
	default:
		if out.Message != "" {
			return QRStatus{}, errors.New(out.Message)
		}
		return QRStatus{}, fmt.Errorf("检查扫码状态失败（code=%d）", res.Code)
	}
}

func extractSessionCookies(cookies []*http.Cookie) Session {
	var s Session
	for _, ck := range cookies {
		switch ck.Name {
		case "MUSIC_U":
			if v := strings.TrimSpace(ck.Value); v != "" {
				s.MusicU = v
			}
		case "__csrf":
			if v := strings.TrimSpace(ck.Value); v != "" {
				s.CSRF = v
			}
		}
	}
	return s
}

// Account verifies the active session and returns the user's profile info.
func (c *Client) Account(ctx context.Context, sess Session) (AccountInfo, error) {
	if !sess.Valid() {
		return AccountInfo{}, errors.New("请先登录网易云音乐")
	}
	body, _, err := c.postWEAPI(ctx, "/weapi/w/nuser/account/get", map[string]any{}, sess)
	if err != nil {
		return AccountInfo{}, err
	}
	var res struct {
		Code    int `json:"code"`
		Account *struct {
			ID      int64 `json:"id"`
			VIPType int   `json:"vipType"`
		} `json:"account"`
		Profile *struct {
			UserID   int64  `json:"userId"`
			Nickname string `json:"nickname"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return AccountInfo{}, errors.New("无法解析网易云账号信息")
	}
	if res.Code != 200 || res.Profile == nil || res.Profile.UserID == 0 {
		return AccountInfo{}, errors.New("网易云登录已失效，请重新扫码")
	}
	info := AccountInfo{
		UserID:   res.Profile.UserID,
		Nickname: strings.TrimSpace(res.Profile.Nickname),
	}
	if res.Account != nil {
		info.VIPType = res.Account.VIPType
	}
	return info, nil
}

// UserPlaylists returns the user's created and collected playlists.
func (c *Client) UserPlaylists(ctx context.Context, sess Session, uid int64, limit, offset int) ([]Playlist, error) {
	if !sess.Valid() {
		return nil, errors.New("请先登录网易云音乐")
	}
	if uid == 0 {
		acc, err := c.Account(ctx, sess)
		if err != nil {
			return nil, err
		}
		uid = acc.UserID
	}
	if limit <= 0 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	body, _, err := c.postWEAPI(ctx, "/weapi/user/playlist", map[string]any{
		"uid":          uid,
		"limit":        limit,
		"offset":       offset,
		"includeVideo": true,
	}, sess)
	if err != nil {
		return nil, err
	}
	var res struct {
		Code     int `json:"code"`
		Playlist []struct {
			ID          int64   `json:"id"`
			Name        string  `json:"name"`
			CoverImgURL string  `json:"coverImgUrl"`
			PlayCount   float64 `json:"playCount"`
			TrackCount  int     `json:"trackCount"`
			Subscribed  bool    `json:"subscribed"`
			SpecialType int     `json:"specialType"`
			Creator     struct {
				UserID   int64  `json:"userId"`
				Nickname string `json:"nickname"`
			} `json:"creator"`
		} `json:"playlist"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("无法解析网易云歌单列表")
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("获取歌单失败（code=%d）", res.Code)
	}
	out := make([]Playlist, 0, len(res.Playlist))
	for _, p := range res.Playlist {
		if p.ID == 0 || strings.TrimSpace(p.Name) == "" {
			continue
		}
		sub := fmt.Sprintf("%d 首", p.TrackCount)
		if p.Subscribed && strings.TrimSpace(p.Creator.Nickname) != "" {
			sub += " · 收藏自 " + strings.TrimSpace(p.Creator.Nickname)
		}
		out = append(out, Playlist{
			ID:          strconv.FormatInt(p.ID, 10),
			Name:        strings.TrimSpace(p.Name),
			Subtitle:    sub,
			CoverURL:    normalizeCoverURL(p.CoverImgURL),
			PlayCount:   int64(p.PlayCount),
			TrackCount:  p.TrackCount,
			Creator:     strings.TrimSpace(p.Creator.Nickname),
			Subscribed:  p.Subscribed,
			SpecialType: p.SpecialType,
		})
	}
	return out, nil
}

// RecommendPlaylists returns personalized recommended playlists when logged in,
// or falls back to public recommended playlists (/weapi/personalized/playlist) when anonymous.
func (c *Client) RecommendPlaylists(ctx context.Context, sess Session) ([]Playlist, error) {
	if !sess.Valid() {
		return c.publicRecommendPlaylists(ctx)
	}
	body, _, err := c.postWEAPI(ctx, "/weapi/v1/discovery/recommend/resource", map[string]any{}, sess)
	if err != nil {
		return nil, err
	}
	var res struct {
		Code      int `json:"code"`
		Recommend []struct {
			ID         int64   `json:"id"`
			Name       string  `json:"name"`
			PicURL     string  `json:"picUrl"`
			Playcount  float64 `json:"playcount"`
			TrackCount int     `json:"trackCount"`
			Copywriter string  `json:"copywriter"`
		} `json:"recommend"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("无法解析网易云推荐歌单")
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("获取推荐歌单失败（code=%d）", res.Code)
	}
	out := make([]Playlist, 0, len(res.Recommend))
	for _, p := range res.Recommend {
		if p.ID == 0 || strings.TrimSpace(p.Name) == "" {
			continue
		}
		sub := strings.TrimSpace(p.Copywriter)
		if sub == "" && p.TrackCount > 0 {
			sub = fmt.Sprintf("%d 首", p.TrackCount)
		}
		out = append(out, Playlist{
			ID:         strconv.FormatInt(p.ID, 10),
			Name:       strings.TrimSpace(p.Name),
			Subtitle:   sub,
			CoverURL:   normalizeCoverURL(p.PicURL),
			PlayCount:  int64(p.Playcount),
			TrackCount: p.TrackCount,
		})
	}
	return out, nil
}

func (c *Client) publicRecommendPlaylists(ctx context.Context) ([]Playlist, error) {
	body, _, err := c.postWEAPI(ctx, "/weapi/personalized/playlist", map[string]any{
		"limit": 30,
		"total": true,
		"n":     1000,
	}, Session{})
	if err != nil {
		return nil, err
	}
	var res struct {
		Code   int `json:"code"`
		Result []struct {
			ID         int64   `json:"id"`
			Name       string  `json:"name"`
			PicURL     string  `json:"picUrl"`
			PlayCount  float64 `json:"playCount"`
			TrackCount int     `json:"trackCount"`
			Copywriter string  `json:"copywriter"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("无法解析网易云推荐歌单")
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("获取推荐歌单失败（code=%d）", res.Code)
	}
	out := make([]Playlist, 0, len(res.Result))
	for _, p := range res.Result {
		if p.ID == 0 || strings.TrimSpace(p.Name) == "" {
			continue
		}
		sub := strings.TrimSpace(p.Copywriter)
		if sub == "" && p.TrackCount > 0 {
			sub = fmt.Sprintf("%d 首", p.TrackCount)
		}
		out = append(out, Playlist{
			ID:         strconv.FormatInt(p.ID, 10),
			Name:       strings.TrimSpace(p.Name),
			Subtitle:   sub,
			CoverURL:   normalizeCoverURL(p.PicURL),
			PlayCount:  int64(p.PlayCount),
			TrackCount: p.TrackCount,
		})
	}
	return out, nil
}

// DailySongs returns the logged-in user's daily recommended songs.
func (c *Client) DailySongs(ctx context.Context, sess Session) ([]Track, error) {
	if !sess.Valid() {
		return nil, errors.New("请先登录网易云音乐")
	}
	body, _, err := c.postWEAPI(ctx, "/weapi/v3/discovery/recommend/songs", map[string]any{}, sess)
	if err != nil {
		return nil, err
	}
	var res struct {
		Code int `json:"code"`
		Data struct {
			DailySongs []rawSong `json:"dailySongs"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("无法解析每日推荐")
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("获取每日推荐失败（code=%d）", res.Code)
	}
	return convertSongs(res.Data.DailySongs, nil), nil
}

// IntelligenceList fetches the NetEase Heartbeat Mode (心动模式) mixed queue
// seeded from a liked song and the user's liked playlist (specialType == 5).
func (c *Client) IntelligenceList(ctx context.Context, sess Session, songID, playlistID, startMusicID string, count int) ([]IntelligenceTrack, error) {
	if !sess.Valid() {
		return nil, errors.New("请先登录网易云音乐")
	}
	sid, err := strconv.ParseInt(strings.TrimSpace(songID), 10, 64)
	if err != nil || sid <= 0 {
		return nil, errors.New("种子歌曲编号无效")
	}
	pid, err := strconv.ParseInt(strings.TrimSpace(playlistID), 10, 64)
	if err != nil || pid <= 0 {
		return nil, errors.New("红心歌单编号无效")
	}
	startID := sid
	if raw := strings.TrimSpace(startMusicID); raw != "" {
		if parsed, pErr := strconv.ParseInt(raw, 10, 64); pErr == nil && parsed > 0 {
			startID = parsed
		}
	}
	if count <= 0 {
		count = 1
	}
	body, _, err := c.postWEAPI(ctx, "/weapi/playmode/intelligence/list", map[string]any{
		"songId":       sid,
		"type":         "fromPlayOne",
		"playlistId":   pid,
		"startMusicId": startID,
		"count":        count,
	}, sess)
	if err != nil {
		return nil, err
	}
	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    []struct {
			ID          int64    `json:"id"`
			Recommended bool     `json:"recommended"`
			SongInfo    *rawSong `json:"songInfo"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("无法解析心动模式歌单")
	}
	if res.Code != 200 {
		if msg := strings.TrimSpace(res.Message); msg != "" {
			return nil, errors.New(msg)
		}
		return nil, fmt.Errorf("获取心动模式失败（code=%d）", res.Code)
	}
	out := make([]IntelligenceTrack, 0, len(res.Data))
	for _, item := range res.Data {
		if item.SongInfo == nil {
			continue
		}
		converted := convertSongs([]rawSong{*item.SongInfo}, nil)
		if len(converted) == 0 {
			continue
		}
		out = append(out, IntelligenceTrack{
			Track:       converted[0],
			Recommended: item.Recommended,
		})
	}
	return out, nil
}

// PlaylistTracks fetches a playlist's first-page track list (capped at maxPlaylistTracks),
// batching /weapi/v3/song/detail when trackIds contains more items than the initial tracks array.
func (c *Client) PlaylistTracks(ctx context.Context, sess Session, playlistID string) (PlaylistDetail, error) {
	pid, err := strconv.ParseInt(strings.TrimSpace(playlistID), 10, 64)
	if err != nil || pid <= 0 {
		return PlaylistDetail{}, errors.New("歌单编号无效")
	}
	body, _, err := c.postWEAPI(ctx, "/weapi/v6/playlist/detail", map[string]any{
		"id": pid,
		"n":  maxPlaylistTracks,
		"s":  0,
	}, sess)
	if err != nil {
		return PlaylistDetail{}, err
	}
	var res struct {
		Code       int            `json:"code"`
		Privileges []rawPrivilege `json:"privileges"`
		Playlist   *struct {
			ID          int64     `json:"id"`
			Name        string    `json:"name"`
			CoverImgURL string    `json:"coverImgUrl"`
			TrackCount  int       `json:"trackCount"`
			Tracks      []rawSong `json:"tracks"`
			TrackIDs    []struct {
				ID int64 `json:"id"`
			} `json:"trackIds"`
		} `json:"playlist"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return PlaylistDetail{}, errors.New("无法解析歌单详情")
	}
	if res.Code != 200 || res.Playlist == nil {
		return PlaylistDetail{}, fmt.Errorf("获取歌单详情失败（code=%d）", res.Code)
	}

	privMap := indexPrivileges(res.Privileges)
	initial := convertSongs(res.Playlist.Tracks, privMap)
	if len(initial) > maxPlaylistTracks {
		initial = initial[:maxPlaylistTracks]
	}
	allIDs := make([]int64, 0, len(res.Playlist.TrackIDs))
	for _, item := range res.Playlist.TrackIDs {
		if item.ID > 0 {
			allIDs = append(allIDs, item.ID)
		}
	}
	total := max(res.Playlist.TrackCount, len(allIDs), len(initial))
	detail := PlaylistDetail{
		ID:         strconv.FormatInt(res.Playlist.ID, 10),
		Name:       strings.TrimSpace(res.Playlist.Name),
		CoverURL:   normalizeCoverURL(res.Playlist.CoverImgURL),
		TrackCount: total,
		TrackIDs:   allIDs,
		Tracks:     initial,
	}

	limit := min(len(res.Playlist.TrackIDs), maxPlaylistTracks)
	if limit > len(detail.Tracks) {
		have := make(map[string]Track, len(detail.Tracks))
		for _, t := range detail.Tracks {
			have[t.ID] = t
		}
		var missing []int64
		for _, item := range res.Playlist.TrackIDs[:limit] {
			if item.ID <= 0 {
				continue
			}
			if _, ok := have[strconv.FormatInt(item.ID, 10)]; !ok {
				missing = append(missing, item.ID)
			}
		}
		if len(missing) > 0 {
			var (
				mu  sync.Mutex
				wg  sync.WaitGroup
				sem = make(chan struct{}, 4)
			)
			for i := 0; i < len(missing); i += songDetailBatchSize {
				batch := missing[i:min(i+songDetailBatchSize, len(missing))]
				wg.Add(1)
				sem <- struct{}{}
				go func(ids []int64) {
					defer wg.Done()
					defer func() { <-sem }()
					extra, err := c.SongDetails(ctx, sess, ids)
					if err != nil {
						return
					}
					mu.Lock()
					for _, t := range extra {
						have[t.ID] = t
					}
					mu.Unlock()
				}(batch)
			}
			wg.Wait()
		}

		ordered := make([]Track, 0, limit)
		for _, item := range res.Playlist.TrackIDs[:limit] {
			if t, ok := have[strconv.FormatInt(item.ID, 10)]; ok {
				ordered = append(ordered, t)
			}
		}
		if len(ordered) > 0 {
			detail.Tracks = ordered
		}
	}
	detail.Truncated = detail.TrackCount > len(detail.Tracks)
	return detail, nil
}

// SongDetails fetches metadata for a batch of song IDs via /weapi/v3/song/detail.
func (c *Client) SongDetails(ctx context.Context, sess Session, ids []int64) ([]Track, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	type idItem struct {
		ID int64 `json:"id"`
	}
	items := make([]idItem, 0, len(ids))
	for _, id := range ids {
		if id > 0 {
			items = append(items, idItem{ID: id})
		}
	}
	cJSON, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	body, _, err := c.postWEAPI(ctx, "/weapi/v3/song/detail", map[string]any{
		"c": string(cJSON),
	}, sess)
	if err != nil {
		return nil, err
	}
	var res struct {
		Code       int            `json:"code"`
		Songs      []rawSong      `json:"songs"`
		Privileges []rawPrivilege `json:"privileges"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("无法解析歌曲详情")
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("获取歌曲详情失败（code=%d）", res.Code)
	}
	return convertSongs(res.Songs, indexPrivileges(res.Privileges)), nil
}

// SearchSongs searches NetEase songs directly via /weapi/cloudsearch/get/web.
func (c *Client) SearchSongs(ctx context.Context, sess Session, query string, limit int) ([]Track, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("请输入搜索关键词")
	}
	if limit <= 0 {
		limit = 20
	}
	body, _, err := c.postWEAPI(ctx, "/weapi/cloudsearch/get/web", map[string]any{
		"s":      query,
		"type":   1,
		"limit":  limit,
		"offset": 0,
		"total":  true,
	}, sess)
	if err != nil {
		return nil, err
	}
	var res struct {
		Code   int `json:"code"`
		Result struct {
			Songs []rawSong `json:"songs"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("无法解析网易云搜索结果")
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("网易云搜索失败（code=%d）", res.Code)
	}
	return convertSongs(res.Result.Songs, nil), nil
}

type rawPrivilege struct {
	ID int64 `json:"id"`
	ST int   `json:"st"`
}

type rawSong struct {
	ID        int64         `json:"id"`
	Name      string        `json:"name"`
	DT        int           `json:"dt"` // milliseconds
	Fee       int           `json:"fee"`
	Privilege *rawPrivilege `json:"privilege"`
	AR        []struct {
		Name string `json:"name"`
	} `json:"ar"`
	AL struct {
		Name   string `json:"name"`
		PicURL string `json:"picUrl"`
	} `json:"al"`
}

func indexPrivileges(list []rawPrivilege) map[int64]rawPrivilege {
	if len(list) == 0 {
		return nil
	}
	m := make(map[int64]rawPrivilege, len(list))
	for _, p := range list {
		if p.ID > 0 {
			m[p.ID] = p
		}
	}
	return m
}

func convertSongs(list []rawSong, privs map[int64]rawPrivilege) []Track {
	out := make([]Track, 0, len(list))
	for _, s := range list {
		if s.ID <= 0 || strings.TrimSpace(s.Name) == "" {
			continue
		}
		artists := make([]string, 0, len(s.AR))
		for _, a := range s.AR {
			if name := strings.TrimSpace(a.Name); name != "" {
				artists = append(artists, name)
			}
		}
		unavailable := false
		if p, ok := privs[s.ID]; ok && p.ST < 0 {
			unavailable = true
		} else if s.Privilege != nil && s.Privilege.ST < 0 {
			unavailable = true
		}
		out = append(out, Track{
			ID:          strconv.FormatInt(s.ID, 10),
			Title:       strings.TrimSpace(s.Name),
			Artist:      strings.Join(artists, " / "),
			Album:       strings.TrimSpace(s.AL.Name),
			CoverURL:    normalizeCoverURL(s.AL.PicURL),
			Duration:    s.DT / 1000,
			Fee:         s.Fee,
			VIP:         s.Fee == 1,
			Unavailable: unavailable,
		})
	}
	return out
}

// SongURL resolves a playable audio stream URL for a NetEase song ID,
// preferring the highest available tier (defaulting to jymaster, which NetEase
// automatically negotiates down to the best tier permitted for the track/account)
// and falling back to exhigh/standard if a higher tier returns no stream.
func (c *Client) SongURL(ctx context.Context, s Session, songID, level string) (StreamURL, error) {
	id := strings.TrimSpace(songID)
	if id == "" {
		return StreamURL{}, errors.New("缺少歌曲 ID")
	}
	level = strings.TrimSpace(level)
	if level == "" {
		level = "jymaster"
	}
	levels := []string{level}
	switch level {
	case "standard":
	case "exhigh", "higher":
		levels = append(levels, "standard")
	default:
		levels = append(levels, "exhigh", "standard")
	}
	var lastErr error
	for _, lv := range levels {
		st, err := c.fetchSongURL(ctx, s, id, lv)
		if err == nil && st.URL != "" {
			return st, nil
		}
		if err != nil && lastErr == nil {
			lastErr = err
		}
	}
	if lastErr != nil {
		return StreamURL{}, lastErr
	}
	return StreamURL{}, errors.New("当前曲目暂无可用音源")
}

func encodeTypeForLevel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "standard", "higher", "exhigh":
		return "mp3"
	default:
		return "flac"
	}
}

func (c *Client) fetchSongURL(ctx context.Context, s Session, songID, level string) (StreamURL, error) {
	body, _, err := c.postWEAPI(ctx, "/weapi/song/enhance/player/url/v1", map[string]any{
		"ids":        "[" + songID + "]",
		"level":      level,
		"encodeType": encodeTypeForLevel(level),
	}, s)
	if err != nil {
		return StreamURL{}, err
	}
	var res struct {
		Code int `json:"code"`
		Data []struct {
			URL           string          `json:"url"`
			Level         string          `json:"level"`
			Type          string          `json:"type"`
			BR            int             `json:"br"`
			Time          int             `json:"time"`
			FreeTrialInfo json.RawMessage `json:"freeTrialInfo"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return StreamURL{}, errors.New("无法解析网易云播放地址")
	}
	if res.Code != 200 {
		return StreamURL{}, fmt.Errorf("获取网易云播放地址失败（code=%d）", res.Code)
	}
	if len(res.Data) == 0 {
		return StreamURL{}, nil
	}
	d := res.Data[0]
	u := strings.TrimSpace(d.URL)
	if strings.HasPrefix(u, "http://") {
		u = "https://" + strings.TrimPrefix(u, "http://")
	}
	rawTrial := strings.TrimSpace(string(d.FreeTrialInfo))
	trial := rawTrial != "" && rawTrial != "null"
	return StreamURL{
		URL:      u,
		Level:    strings.TrimSpace(d.Level),
		Type:     strings.TrimSpace(d.Type),
		Bitrate:  d.BR,
		Duration: d.Time / 1000,
		Trial:    trial,
	}, nil
}

// LyricLine represents a single timestamped lyric line.
type LyricLine struct {
	TimeSec float64 `json:"timeSec"`
	Text    string  `json:"text"`
}

// SongTimedLyrics fetches timestamped lyric lines for a NetEase song ID.
func (c *Client) SongTimedLyrics(ctx context.Context, s Session, songID string) ([]LyricLine, error) {
	id := strings.TrimSpace(songID)
	if id == "" {
		return nil, nil
	}
	body, _, err := c.postWEAPI(ctx, "/weapi/song/lyric", map[string]any{
		"id": id,
		"lv": -1,
		"kv": -1,
		"tv": -1,
	}, s)
	if err != nil {
		return nil, err
	}
	var res struct {
		Code int `json:"code"`
		LRC  struct {
			Lyric string `json:"lyric"`
		} `json:"lrc"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, errors.New("无法解析网易云歌词")
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("获取网易云歌词失败（code=%d）", res.Code)
	}
	return parseTimedLRC(res.LRC.Lyric), nil
}

// SongLyrics fetches plain lyric lines for a NetEase song ID.
func (c *Client) SongLyrics(ctx context.Context, s Session, songID string) ([]string, error) {
	timed, err := c.SongTimedLyrics(ctx, s, songID)
	if err != nil || len(timed) == 0 {
		return nil, err
	}
	out := make([]string, 0, len(timed))
	for _, line := range timed {
		out = append(out, line.Text)
	}
	return out, nil
}

func parseLRCTag(tag string) (float64, bool) {
	parts := strings.Split(tag, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}
	min, err := strconv.Atoi(parts[0])
	if err != nil || min < 0 {
		return 0, false
	}
	if len(parts) == 3 {
		sec, err1 := strconv.Atoi(parts[1])
		frac, err2 := strconv.Atoi(parts[2])
		if err1 != nil || err2 != nil || sec < 0 || frac < 0 {
			return 0, false
		}
		div := 100.0
		if len(parts[2]) == 3 {
			div = 1000.0
		} else if len(parts[2]) == 1 {
			div = 10.0
		}
		return float64(min*60+sec) + float64(frac)/div, true
	}
	sec, err := strconv.ParseFloat(parts[1], 64)
	if err != nil || sec < 0 {
		return 0, false
	}
	return float64(min*60) + sec, true
}

func parseTimedLRC(raw string) []LyricLine {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var timed []LyricLine
	var untimed []LyricLine
	var offsetSec float64
	for _, line := range lines {
		s := strings.TrimSpace(line)
		var stamps []float64
		for strings.HasPrefix(s, "[") {
			end := strings.IndexByte(s, ']')
			if end <= 0 {
				break
			}
			tag := strings.TrimSpace(s[1:end])
			s = strings.TrimSpace(s[end+1:])
			if strings.HasPrefix(strings.ToLower(tag), "offset:") {
				if ms, err := strconv.Atoi(strings.TrimSpace(tag[7:])); err == nil {
					offsetSec = float64(ms) / 1000.0
				}
				continue
			}
			if sec, ok := parseLRCTag(tag); ok {
				stamps = append(stamps, sec)
			}
		}
		if s == "" {
			continue
		}
		if len(stamps) > 0 {
			for _, st := range stamps {
				timed = append(timed, LyricLine{TimeSec: st, Text: s})
			}
		} else {
			untimed = append(untimed, LyricLine{TimeSec: -1, Text: s})
		}
	}
	if len(timed) == 0 {
		return untimed
	}
	if offsetSec != 0 {
		for i := range timed {
			timed[i].TimeSec -= offsetSec
			if timed[i].TimeSec < 0 {
				timed[i].TimeSec = 0
			}
		}
	}
	slices.SortStableFunc(timed, func(a, b LyricLine) int {
		if a.TimeSec < b.TimeSec {
			return -1
		}
		if a.TimeSec > b.TimeSec {
			return 1
		}
		return 0
	})
	return timed
}
