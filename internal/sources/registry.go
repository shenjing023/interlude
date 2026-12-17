package sources

import "slices"

const (
	SearchTracks        = "tracks"
	SearchVideos        = "videos"
	SearchOfficialPage  = "official"
	SearchNetEaseAction = "netease-search"
	SearchYouTubeAction = "youtube-search"
)

// Provider describes capabilities exposed by Interlude, not what an external
// platform might support. VideoLink is a visible player, never an audio stream.
type Provider struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Icon        string `json:"icon"`
	Search      string `json:"search"`
	Action      string `json:"action,omitempty"`
	Capability  string `json:"capability,omitempty"`
	VideoLink   string `json:"videoLink,omitempty"`
	Ready       string `json:"ready"`
	Unavailable string `json:"unavailable,omitempty"`
	SearchHelp  string `json:"searchHelp,omitempty"`
}

var providers = []Provider{
	{ID: NetEase, Label: "网易云音乐", Icon: "note-f", Search: SearchTracks, Action: SearchNetEaseAction, Capability: "neteaseEnabled",
		Ready: "可发起授权", Unavailable: "开放平台应用未配置", SearchHelp: "网易云搜索需要已获批的网易云服务和用户授权。"},
	{ID: Bilibili, Label: "B 站", Icon: "links-f", Search: SearchOfficialPage, VideoLink: "BV 号或完整 B 站链接",
		Ready: "官方搜索页与可见视频备选"},
	{ID: YouTube, Label: "YouTube", Icon: "links-f", Search: SearchVideos, Action: SearchYouTubeAction, Capability: "youtubeEnabled",
		VideoLink: "YouTube 视频链接或 ID", Ready: "Data API 搜索已启用", Unavailable: "搜索待配置，支持粘贴公开视频",
		SearchHelp: "YouTube 搜索需要在间奏服务配置 Data API 密钥。也可以粘贴公开视频链接。"},
}

func Providers() []Provider { return slices.Clone(providers) }

func IsGatewaySearch(action string) bool {
	if action == "" {
		return false
	}
	for _, p := range providers {
		if p.Action == action {
			return true
		}
	}
	return false
}
