// perf-artwork bundles the app-owned atlas recipe for the offline renderer.
package main

import (
	"fmt"
	"os"

	"github.com/evanw/esbuild/pkg/api"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/perf-artwork OUTPUT.js")
		os.Exit(2)
	}
	r := api.Build(api.BuildOptions{
		EntryPoints: []string{"scripts/perf-fixture/plates.ts"}, Bundle: true, Write: true, Outfile: os.Args[1], Format: api.FormatIIFE,
		Alias: map[string]string{"nsgo": "./scripts/perf-fixture/canvas-shim.ts"}, Platform: api.PlatformBrowser, GlobalName: "InterludePlate", Target: api.ES2020,
	})
	if len(r.Errors) > 0 {
		os.Exit(1)
	}
}
