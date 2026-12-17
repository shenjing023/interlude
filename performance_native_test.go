package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type perfFrame struct {
	Theme                   string
	P, Phase, Amount, Pulse float64
	Art, Dir                int
}

//go:embed scripts/perf-fixture/*.tsx nativeui/*.ts nativeui/*.tsx
var perfSources embed.FS

var perfKey = core.NewKey[*core.Signal[perfFrame]]("interlude.perfbench", nil)

func init() {
	tsx.RegisterFunctions("interlude/perfbench", map[string]any{"frame": func(cx *core.Scope) perfFrame { return perfKey.Use(cx).Get() }})
}

// Run synchronously in the real NSGo/Goja Canvas recorder. This is CPU and
// draw-list work, not Android GPU or Android end-to-end frame time.
func TestCanvasPerformance(t *testing.T) {
	if os.Getenv("INTERLUDE_PERF") == "" {
		t.Skip("set INTERLUDE_PERF=1 for performance comparison")
	}
	themes := []string{"sun", "back", "orbit", "radio", "coast", "moon", "catape"}
	if selected := os.Getenv("INTERLUDE_PERF_THEMES"); selected != "" {
		themes = strings.Split(selected, ",")
	}
	frames := 90
	if n, err := strconv.Atoi(os.Getenv("INTERLUDE_PERF_FRAMES")); err == nil && n >= 30 {
		frames = n
	}
	appRoot := compiler.App(perfSources, "scripts/perf-fixture/PerfBench.tsx")
	t.Logf("PERF_ENV %s %s %s procs=%d viewport=390x844 frames=%d", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), frames)
	for _, skin := range themes {
		t.Run(skin, func(t *testing.T) {
			base := perfFrame{Theme: skin, P: .34, Art: 1, Dir: 1}
			var pos *core.Signal[perfFrame]
			var runOn *core.Scope
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				runOn = cx
				pos = core.NewSignal(cx, base)
				c := cx.Child()
				var n core.Node
				c.Run(func() { perfKey.Provide(c, pos); n = appRoot(c) })
				return n
			}, nsgotest.Size(390, 844), nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, Lifecycle: core.LifecycleActive}),
				nsgotest.AssetReader(func(_ context.Context, path string, _ func(int64, int64)) ([]byte, error) {
					return os.ReadFile(filepath.Join("resources", filepath.FromSlash(path)))
				}))
			view := app.Find("id:perf-canvas")
			for _, mode := range []string{"playing", "scrub", "swipe"} {
				times := make([]time.Duration, 0, frames)
				ops := make([]int, 0, frames)
				for i := -24; i < frames; i++ {
					f := base
					f.Phase = float64(i+25) / 60
					switch mode {
					case "playing":
						f.P = .34 + float64(i)*.00025
					case "scrub":
						f.P = float64((i+frames)%frames) / float64(frames)
					case "swipe":
						f.Amount = .15 + .7*float64((i+frames)%frames)/float64(frames)
					}
					start := time.Now()
					runOn.Post(func() { pos.Set(f) })
					app.Settle()
					d := time.Since(start)
					if i >= 0 {
						times = append(times, d)
						ops = append(ops, len(view.Ops))
					}
				}
				slices.Sort(times)
				slices.Sort(ops)
				fmt.Printf("PERF %s %s n=%d p50_us=%.2f p95_us=%.2f ops_p50=%d ops_p95=%d\n", skin, mode, frames, float64(times[frames/2])/1000, float64(times[(frames-1)*95/100])/1000, ops[frames/2], ops[(frames-1)*95/100])
			}
		})
	}
}
