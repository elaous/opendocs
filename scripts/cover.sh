#!/usr/bin/env bash
# Total statement coverage of the packages that build natively (cmd/opendocs and e2e are not counted).
set -euo pipefail
cd "$(dirname "$0")/.."
profile="${COVER_PROFILE:-$(mktemp)}"
packages=$(go list ./... | grep -v -e '/cmd/opendocs$' -e '/e2e$')
# shellcheck disable=SC2086
go test -coverprofile="$profile" -covermode=set $packages >/dev/null
total=$(go tool cover -func="$profile" | awk '/^total:/ {print $3}')
echo "statement coverage of native packages: $total ($(date -u +%Y-%m-%d))"
