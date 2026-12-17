#!/bin/sh
# Build the native app against a Java runtime rebuilt from the same pinned NSGo source.
# The transient Go workspace never edits go.mod or the Go module cache.
set -eu

cd "$(dirname "$0")/.."
project=$(pwd -P)
export ANDROID_HOME="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}"
if [ -z "$ANDROID_HOME" ]; then
  echo "Set ANDROID_HOME to an SDK with Android platform 36 and build-tools 36." >&2
  exit 1
fi

GOWORK=off go mod download github.com/nsgo-dev/nsgo
version=$(GOWORK=off go list -m -f '{{.Version}}' github.com/nsgo-dev/nsgo)
module=$(GOWORK=off go list -m -f '{{.Dir}}' github.com/nsgo-dev/nsgo)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/interlude-nsgo.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
cp -R "$module" "$tmp/nsgo"
# The module cache's copied folders are read-only; only touch this copy.
chmod -R u+rwX "$tmp/nsgo"
runtime="$tmp/nsgo/internal/platform/android/runtime"
printf "Rebuilding Android runtime for lockfile NSGo %s\n" "$version"
sh "$runtime/build.sh"

export GOWORK="$tmp/go.work"
(cd "$tmp" && go work init "$project" "$tmp/nsgo")
go tool nsgo build -target android_arm64 -release -open=false "$@"
