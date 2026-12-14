#!/usr/bin/env bash
# Usage: check.sh  — format, native zine tests, js/wasm vet, and the zine e2e tests.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
gofmt -l cmd internal e2e | (! grep .)
go test -count=1 ./internal/zine/...
GOOS=js GOARCH=wasm go vet ./cmd/opendocs/...
go vet -tags e2e ./e2e/
GOJIBERRY_REQUIRE_BROWSER=1 go test -tags e2e -count=1 -run 'Imposed|PrintOptions|Preview' ./e2e
make vet test
