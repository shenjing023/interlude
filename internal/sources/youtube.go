package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const youtubeSearch = "https://www.googleapis.com/youtube/v3/search"

var pageToken = regexp.MustCompile(`^[A-Za-z0-9_.=-]{1,240}$`)

type YouTubeSearch struct {
	APIKey string
	HTTP   *http.Client
}

func (s YouTubeSearch) Search(ctx context.Context, query, page string) ([]Video, string, error) {
	if s.APIKey == "" {
		return nil, "", errors.New("YouTube 搜索尚未配置")
	}
	query, err := Query(query)
	if err != nil {
		return nil, "", err
	}
	p := url.Values{
		"part":            {"snippet"},
		"type":            {"video"},
		"videoCategoryId": {"10"},
		"videoEmbeddable": {"true"},
		"videoSyndicated": {"true"},
		"maxResults":      {"12"},
		"q":               {query},
		"fields":          {"nextPageToken,items(id(videoId),snippet(title,channelTitle,thumbnails(default,medium)))"},
	}
	if page != "" {
		if !pageToken.MatchString(page) {
			return nil, "", errors.New("页码令牌无效")
		}
		p.Set("pageToken", page)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, youtubeSearch+"?"+p.Encode(), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("X-Goog-Api-Key", s.APIKey)
	client := s.HTTP
	if client == nil {
		client = &http.Client{CheckRedirect: noRedirect}
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, "", errors.New("暂时连不上 YouTube 搜索")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("YouTube 搜索暂不可用（%d）", res.StatusCode)
	}
	var body struct {
		NextPageToken string
		Items         []struct {
			ID      struct{ VideoID string }
			Snippet struct {
				Title, ChannelTitle string
				Thumbnails          map[string]struct{ URL string }
			}
		}
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 256<<10)).Decode(&body); err != nil {
		return nil, "", errors.New("YouTube 搜索返回格式异常")
	}
	out := make([]Video, 0, len(body.Items))
	for _, r := range body.Items {
		v := Video{Provider: YouTube, ID: r.ID.VideoID, Title: r.Snippet.Title, Channel: r.Snippet.ChannelTitle}
		if !v.Valid() {
			continue
		}
		for _, tier := range []string{"medium", "default"} {
			c := r.Snippet.Thumbnails[tier].URL
			if image, err := url.Parse(c); err == nil && image.Scheme == "https" && image.Host == "i.ytimg.com" && image.User == nil && strings.HasPrefix(image.Path, "/vi/"+v.ID+"/") {
				v.Thumbnail = c
				break
			}
		}
		out = append(out, v)
	}
	next := body.NextPageToken
	if !pageToken.MatchString(next) {
		next = ""
	}
	return out, next, nil
}

func noRedirect(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
