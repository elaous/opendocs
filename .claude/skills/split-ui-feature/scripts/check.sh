#!/usr/bin/env bash
# Usage: check.sh — what every ui split MUST pass before the pull request: format, vet in every tag set, tests,
# string literals unchanged against main, and a graphify-out/ with no local change. make lint is left to CI when the local Go version is too old.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
gofmt -l cmd internal | (! grep .)
for tags in "" experimental exp_map exp_forms exp_forms,exp_forms_submit; do
  echo "vet js/wasm tags=[$tags]"
  GOOS=js GOARCH=wasm go vet -tags "$tags" ./cmd/opendocs
done
make vet test
git add -N cmd/opendocs
base=$(git merge-base HEAD origin/main)
strings() { git diff -U0 "$base" -- cmd/opendocs | grep "^$1" | grep -v "^$1$1" | grep -oE '"([^"\\]|\\.)*"' | grep -v '^"github.com/' | sort; }
changed=$(diff <(strings -) <(strings +) | grep '^[<>]' || true)
if [ -n "$changed" ]; then
  echo "string literals differ between main and this branch (import paths are ignored):"
  echo "$changed"
  exit 1
fi
git diff --quiet -- graphify-out || { echo "graphify-out/ is modified: git checkout -- graphify-out"; exit 1; }
if git status --short | grep -q graphify-out; then echo "graphify-out/ has untracked changes"; exit 1; fi
echo OK
