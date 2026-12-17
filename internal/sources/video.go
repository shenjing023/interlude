// Package sources describes approved external search and foreground players.
// A platform video ref is never a downloadable or native audio URI.
package sources

import (
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	YouTube     = "youtube"
	Bilibili    = "bilibili"
	NetEase     = "netease"
	AppIdentity = "com.shenjing023.interlude"
)

var (
	youtubeID  = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	bilibiliID = regexp.MustCompile(`^BV[A-Za-z0-9]{10}$`)
	decimalID  = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)
)

type Video struct {
	Provider  string `json:"provider"`
	ID        string `json:"id"`
	Page      int    `json:"page,omitempty"`
	Title     string `json:"title,omitempty"`
	Channel   string `json:"channel,omitempty"`
	Thumbnail string `json:"thumbnail,omitempty"`
}

func Query(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > 100 || strings.ContainsFunc(s, unicode.IsControl) {
		return "", errors.New("请输入 1–100 个字符的歌曲名或歌手名")
	}
	return s, nil
}

func (v Video) Valid() bool {
	switch v.Provider {
	case YouTube:
		return youtubeID.MatchString(v.ID) && v.Page == 0
	case Bilibili:
		return bilibiliID.MatchString(v.ID) && v.Page >= 0 && v.Page <= 500
	default:
		return false
	}
}

func ParseVideo(provider, input string) (Video, error) {
	v := Video{Provider: provider}
	input = strings.TrimSpace(input)
	if len(input) > 650 {
		return v, errors.New("视频链接太长")
	}
	if v.ID = input; v.Valid() {
		return v, nil
	}
	v.ID = ""
	u, err := url.Parse(input)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Host != u.Hostname() {
		return v, errors.New("请粘贴平台的 HTTPS 视频链接或视频编号")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch provider {
	case YouTube:
		switch strings.ToLower(u.Hostname()) {
		case "youtu.be":
			if len(parts) == 1 {
				v.ID = parts[0]
			}
		case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
			if len(parts) == 1 && parts[0] == "watch" {
				v.ID = u.Query().Get("v")
			}
			if len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "embed" || parts[0] == "live") {
				v.ID = parts[1]
			}
		}
	case Bilibili:
		switch strings.ToLower(u.Hostname()) {
		case "bilibili.com", "www.bilibili.com", "m.bilibili.com":
			if len(parts) == 2 && parts[0] == "video" {
				v.ID = parts[1]
			}
		case "player.bilibili.com":
			if u.Path == "/player.html" {
				v.ID = u.Query().Get("bvid")
			}
		}
		if p := u.Query().Get("p"); p != "" {
			v.Page, err = strconv.Atoi(p)
			if err != nil || v.Page < 1 {
				return v, errors.New("B 站视频集数无效")
			}
		}
	}
	if !v.Valid() {
		return v, errors.New("链接不是该平台的有效视频。B 站短链请先复制展开后的 BV 链接。")
	}
	return v, nil
}

func (v Video) Embed() string {
	if !v.Valid() {
		return ""
	}
	if v.Provider == YouTube {
		return "https://www.youtube.com/embed/" + v.ID + "?playsinline=1&autoplay=0"
	}
	q := url.Values{"bvid": {v.ID}, "autoplay": {"0"}}
	if v.Page > 0 {
		q.Set("p", strconv.Itoa(v.Page))
	}
	return "https://player.bilibili.com/player.html?" + q.Encode()
}

func (v Video) Official() string {
	if !v.Valid() {
		return ""
	}
	if v.Provider == YouTube {
		return "https://www.youtube.com/watch?v=" + v.ID
	}
	u := "https://www.bilibili.com/video/" + v.ID + "/"
	if v.Page > 0 {
		u += "?p=" + strconv.Itoa(v.Page)
	}
	return u
}

func OfficialSearch(provider, raw string) string {
	query, err := Query(raw)
	if err != nil {
		return ""
	}
	switch provider {
	case Bilibili:
		return "https://search.bilibili.com/all?" + url.Values{"keyword": {query}}.Encode()
	case YouTube:
		return "https://www.youtube.com/results?" + url.Values{"search_query": {query}}.Encode()
	default:
		return ""
	}
}

func NetEaseLink(kind, id string) string {
	if (kind != "song" && kind != "playlist") || !decimalID.MatchString(id) {
		return ""
	}
	return "https://music.163.com/#/" + kind + "?id=" + id
}
