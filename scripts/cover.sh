#!/usr/bin/env bash
# Total statement coverage of natively built packages; cmd/opendocs and e2e are excluded.
set -euo pipefail
cd "$(dirname "$0")/.."
profile="$(mktemp)"
trap 'rm -f "$profile"' EXIT
packages=$(go list ./... | grep -v -e '^github.com/elaous/opendocs/cmd/opendocs$' -e '^github.com/elaous/opendocs/e2e$')
list=$(echo "$packages" | paste -sd, -)
# shellcheck disable=SC2086
out=$(go test -coverprofile="$profile" -covermode=set -coverpkg="$list" $packages 2>&1) || { echo "$out"; exit 1; }
total=$(go tool cover -func="$profile" | awk '/^total:/ {print $3}')
echo "statement coverage of native packages: $total ($(date -u +%Y-%m-%d))"
