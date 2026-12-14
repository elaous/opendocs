#!/usr/bin/env bash
# Usage: check.sh <pkg>  — vet matrix, native tests of the package, and the browser accessibility subset.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
pkg="${1:?usage: check.sh <pkg>}"
gofmt -l cmd internal | (! grep .)
go test -count=1 "./internal/${pkg}/..."
for f in cmd/opendocs/*_alias.go; do
  for name in $(sed -nE 's/^\t([A-Za-z0-9_]+) +=.*/\1/p' "$f"); do
    grep -lE "(^|[^.A-Za-z0-9_])${name}([^A-Za-z0-9_]|$)" $(ls cmd/opendocs/*.go | grep -v "_alias.go$") >/dev/null || { echo "unused alias ${name} in ${f}"; exit 1; }
  done
done
make vet test
make a11y-test
