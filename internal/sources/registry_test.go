package sources

import "testing"

func TestSourceRegistryDoesNotMislabelSearchOrVideo(t *testing.T) {
	rows := Providers()
	if len(rows) != 3 {
		t.Fatal("unexpected public source count")
	}
	ids := map[string]bool{}
	for _, p := range rows {
		if ids[p.ID] || p.Label == "" {
			t.Fatalf("invalid duplicate/empty source %+v", p)
		}
		ids[p.ID] = true
		switch p.Search {
		case SearchOfficialPage:
			if p.ID != Bilibili || p.Action != "" || p.VideoLink == "" || p.Capability != "" {
				t.Fatalf("official page was labelled as API: %+v", p)
			}
		case SearchTracks:
			if p.ID != NetEase || p.Action != "netease-search" || p.VideoLink != "" || p.Capability == "" {
				t.Fatalf("directory was labelled as video: %+v", p)
			}
		case SearchVideos:
			if p.ID != YouTube || p.Action != "youtube-search" || p.VideoLink == "" || p.Capability == "" {
				t.Fatalf("video search missing required info: %+v", p)
			}
		default:
			t.Fatalf("unsupported search type: %+v", p)
		}
	}
	rows[0].Label = "mutated"
	if Providers()[0].Label == "mutated" {
		t.Fatal("source registry exposed mutable state")
	}
}
