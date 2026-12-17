package sources

// Gateway request/response objects shared by the NSGo app and the optional
// operator-owned service. The UI never receives Gateway session credentials.
type Call struct {
	Action string `json:"action"`
	Query  string `json:"query,omitempty"`
	ID     string `json:"id,omitempty"`
	Page   string `json:"page,omitempty"`
}

type Playlist struct {
	ID         string `json:"id"`
	OriginalID string `json:"originalId,omitempty"`
	Name       string `json:"name"`
	Subtitle   string `json:"subtitle,omitempty"`
	Count      int    `json:"count,omitempty"`
}

type Track struct {
	ID         string `json:"id"`
	OriginalID string `json:"originalId,omitempty"`
	Title      string `json:"title"`
	Artist     string `json:"artist,omitempty"`
	Album      string `json:"album,omitempty"`
	Duration   int    `json:"duration,omitempty"`
	Playable   bool   `json:"playable,omitempty"`
}

type Reply struct {
	OK             bool       `json:"ok"`
	Error          string     `json:"error,omitempty"`
	NetEaseEnabled bool       `json:"neteaseEnabled,omitempty"`
	YouTubeEnabled bool       `json:"youtubeEnabled,omitempty"`
	PlayEnabled    bool       `json:"playEnabled,omitempty"`
	Session        string     `json:"session,omitempty"`
	AuthStatus     string     `json:"authStatus,omitempty"`
	AuthURL        string     `json:"authURL,omitempty"`
	Handle         string     `json:"handle,omitempty"`
	RetryAt        int64      `json:"retryAt,omitempty"`
	ExpiresAt      int64      `json:"expiresAt,omitempty"`
	Playlists      []Playlist `json:"playlists,omitempty"`
	Tracks         []Track    `json:"tracks,omitempty"`
	Videos         []Video    `json:"videos,omitempty"`
	Next           string     `json:"next,omitempty"`
	Stream         string     `json:"stream,omitempty"`
}
