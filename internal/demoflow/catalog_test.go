package demoflow

import "testing"

func TestFictionalTrackAvailability(t *testing.T) {
	for _, tt := range []struct {
		id, source string
		available  bool
	}{
		{"letter", NetEase, false}, {"letter", Bilibili, true}, {"letter", YouTube, true},
		{"island", NetEase, false}, {"island", YouTube, true}, {"lights", YouTube, false},
		{"../../arbitrary", YouTube, false}, {"letter", "https://not-a-source.invalid", false},
	} {
		if _, ok := Resolve(Pick{tt.id, tt.source}); ok != tt.available {
			t.Errorf("unexpected availability: %+v", tt)
		}
	}
	q := BuildQueue([]Pick{{"letter", Bilibili}, {"letter", YouTube}, {"lights", NetEase}, {"sunset", NetEase}})
	if len(q) != 2 || q[0].Source != Bilibili || q[1].ID != "sunset" {
		t.Fatal(q)
	}
}
