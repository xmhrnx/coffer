#!/bin/bash
# Build a separate sample app, leaving the real vault and release build alone.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ $(uname -s) == Darwin ]] || { echo "This check requires macOS." >&2; exit 1; }
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
cp -R assets internal ui main.go go.mod go.sum "$work/"
awk '/^\[app\]$/ { print; print "tags = \"demo,memorycheck\""; next }
     /^id = / { print "id = \"app.coffer.memorycheck\""; next }
     { print }' giode.toml >"$work/giode.toml"
cd "$work"
export GOFLAGS=-buildvcs=false
go tool giode build -arch "$(go env GOARCH)" -o MemoryCheck.app macos
./MemoryCheck.app/Contents/MacOS/MemoryCheck | tee result.log | awk '
  { print }
  ENVIRON["GITHUB_ACTIONS"] == "true" && /: peak |^display scale:|^window state:/ { print "::notice::" $0 }
'
grep -q 'macOS memory check passed' result.log
