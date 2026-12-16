package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThemeOrderAndLocalAssets(t *testing.T) {
	want := []string{"逐日", "倒带", "星环", "调频", "海风", "月轨", "磁带"}
	all := All()
	if len(all) != len(want) {
		t.Fatalf("theme count: %d", len(all))
	}
	seen := map[Style]bool{}
	for i, theme := range all {
		if theme.Name != want[i] || seen[theme.Key] {
			t.Fatalf("unexpected theme %s %s", theme.Key, theme.Name)
		}
		seen[theme.Key] = true
		if len(theme.Tracks) != len(theme.Order) || theme.Step(theme.Order[0], -1) != theme.Order[len(theme.Order)-1] {
			t.Fatalf("invalid order for %s", theme.Name)
		}
		indices := map[int]bool{}
		for _, j := range theme.Order {
			track, ok := theme.Track(j)
			if !ok || indices[j] || track.Seconds <= 0 || !strings.HasPrefix(track.Asset, "audio/") {
				t.Fatalf("invalid track at %s/%d: %+v", theme.Name, j, track)
			}
			indices[j] = true
			name := filepath.Join("..", "..", "resources", track.Asset)
			info, err := os.Stat(name)
			if err != nil || info.Size() < 10_000 {
				t.Fatalf("missing original demo audio %q: %v", name, err)
			}
		}
	}
}
func TestColdLaunchDoesNotImmediatelyRepeat(t *testing.T) {
	for _, previous := range All() {
		for range 20 {
			theme, err := Pick(previous.Key)
			if err != nil || theme.Key == "" || theme.Key == previous.Key {
				t.Fatalf("previous=%s theme=%s err=%v", previous.Key, theme.Key, err)
			}
		}
	}
}
