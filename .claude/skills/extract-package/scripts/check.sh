#!/usr/bin/env bash
# Usage: check.sh <pkg>  — vet matrix, native tests of the package, and the browser accessibility subset.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
pkg="${1:?usage: check.sh <pkg>}"
gofmt -l cmd internal | (! grep .)
go test -count=1 "./internal/${pkg}/..."
make vet test
make a11y-test
