#!/bin/sh
# Compare the production NSGo draw path against the pre-optimization artwork.
set -eu
cd "$(dirname "$0")/.."
root=$(pwd)
base_ref=${1:-2c7d21e}
out=${2:-"$root/dist/canvas-perf"}
mkdir -p "$out"
out=$(cd "$out" && pwd)
restore=$(mktemp -d)
trap 'git worktree remove --force "$restore/base" >/dev/null 2>&1 || true; rmdir "$restore"' EXIT
git worktree add --detach "$restore/base" "$base_ref"
for name in nativeui/artwork.ts performance_native_test.go scripts/perf-fixture/PerfBench.tsx; do
  mkdir -p "$restore/base/$(dirname "$name")"
  cp "$name" "$restore/base/$name"
done
export GOMAXPROCS=${GOMAXPROCS:-2} INTERLUDE_PERF=1
export INTERLUDE_PERF_FRAMES=${INTERLUDE_PERF_FRAMES:-150}
# Alternate which version goes first to reduce cold host bias.
for run in 1 2 3; do
  if [ "$run" -eq 2 ]; then
    go test -v -count=1 -run '^TestCanvasPerformance$' . > "$out/optimized-$run.log"
    (cd "$restore/base" && go test -v -count=1 -run '^TestCanvasPerformance$' .) > "$out/baseline-$run.log"
  else
    (cd "$restore/base" && go test -v -count=1 -run '^TestCanvasPerformance$' .) > "$out/baseline-$run.log"
    go test -v -count=1 -run '^TestCanvasPerformance$' . > "$out/optimized-$run.log"
  fi
done
printf 'Same-scenario traces saved in %s\n' "$out"
