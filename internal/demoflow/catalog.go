// Package demoflow contains the offline, fictional platform catalog for the
// end-to-end demonstration. A playable entry points only to an audited app asset.
package demoflow

import (
	"slices"

	"github.com/shenjing023/interlude/internal/catalog"
)

const (
	NetEase  = "netease"
	Bilibili = "bilibili"
	YouTube  = "youtube"
	Play     = "play"
	VIP      = "vip"
	Missing  = "missing"
)

type Song struct {
	ID      string            `json:"id"`
	Title   string            `json:"title"`
	Artist  string            `json:"artist"`
	Seconds int               `json:"seconds"`
	Asset   string            `json:"-"`
	From    map[string]string `json:"from"`
	Lyrics  []string          `json:"lyrics"`
}
type Mix struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Note  string   `json:"note"`
	Songs []string `json:"songs"`
}
type Collection struct {
	Songs           []Song `json:"songs"`
	Mine            []Mix  `json:"mine"`
	Recommendations []Mix  `json:"recommendations"`
	Daily           Mix    `json:"daily"`
	QR              string `json:"qr"`
}
type Pick struct {
	ID     string `json:"id"`
	Source string `json:"source"`
}

var entries = []Song{
	song("sunset", catalog.Sun, 0, Play, Play, Play, "落日把海面点亮", "把今天留在岸上", "先慢慢听一首歌", "等晚风带我们回去"),
	song("letter", catalog.Sun, 2, VIP, Play, Play, "潮水走到脚边", "信里留了一行晚安", "天色渐渐安静", "还有时间听完"),
	song("island", catalog.Sun, 1, Missing, Missing, Play, "小岛也会失眠", "灯火落在窗边", "远处的船刚启航", "等天亮再见面"),
	song("lights", catalog.Sun, 4, VIP, Missing, Missing, "远处一盏灯还亮", "我没赶上最后一班车", "有些路适合安静地走", "回家时别忘了抬头"),
	song("orange", catalog.Rewind, 0, Play, Play, Missing, "橘子味的夏天", "旧磁带转到这一面", "把笑声收进唱片", "周末再听一遍"),
	song("afterglow", catalog.Orbit, 0, Play, Missing, Play, "The train lets go of light", "Leave one window open", "We can follow the afterglow", "Stay until the colors fade"),
	song("moonrise", catalog.Moon, 1, VIP, Play, Missing, "月亮慢慢走", "把窗帘拉开一角", "猫在等下一首歌", "我们也慢一点"),
	song("drive", catalog.Radio, 0, Play, Play, Play, "The road goes quiet", "The sea draws one long line", "The car keeps moving", "We still have a little time"),
	song("shore", catalog.Coast, 0, Play, Play, Missing, "海风吹来一封信", "船影走过黄昏", "把海浪留在耳机里", "走远也能听见"),
}

func song(id string, theme catalog.Style, i int, a, b, c string, lyrics ...string) Song {
	t, ok := catalog.ThemeFor(theme)
	if !ok {
		panic("invalid offline theme")
	}
	asset, ok := t.Track(i)
	if !ok {
		panic("invalid offline fixture")
	}
	return Song{
		ID: id, Title: asset.Title, Artist: asset.Artist, Seconds: asset.Seconds, Asset: asset.Asset,
		From: map[string]string{NetEase: a, Bilibili: b, YouTube: c}, Lyrics: lyrics,
	}
}

func All() Collection {
	return Collection{
		Songs: slices.Clone(entries),
		Mine: []Mix{
			{ID: "created", Title: "海岸录音册", Note: "演示账号创建 · 逐首查找同曲来源", Songs: []string{"sunset", "letter", "island", "lights", "shore"}},
			{ID: "collected", Title: "收藏的夜路", Note: "演示账号收藏", Songs: []string{"afterglow", "moonrise", "drive"}},
			{ID: "empty", Title: "留给下一首", Note: "空歌单演示", Songs: []string{}},
		},
		Recommendations: []Mix{
			{ID: "radar", Title: "傍晚雷达", Note: "模拟网易云推荐 · 含可换源曲目", Songs: []string{"letter", "moonrise", "orange"}},
			{ID: "headphones", Title: "只想安静一会儿", Note: "模拟推荐 · 原创合成试听", Songs: []string{"shore", "sunset", "afterglow"}},
		},
		Daily: Mix{ID: "daily", Title: "今日试听", Note: "模拟日推单曲，不是线上推荐", Songs: []string{"island", "drive", "letter"}},
	}
}

func Lookup(id string) (Song, bool) {
	for _, s := range entries {
		if s.ID == id {
			return s, true
		}
	}
	return Song{}, false
}
func Resolve(p Pick) (Song, bool) {
	s, ok := Lookup(p.ID)
	return s, ok && s.From[p.Source] == Play
}

func BuildQueue(in []Pick) []Pick {
	if len(in) > 30 {
		in = in[:30]
	}
	out := make([]Pick, 0, len(in))
	seen := make(map[string]bool)
	for _, p := range in {
		if _, ok := Resolve(p); !ok || seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		out = append(out, p)
	}
	return out
}
