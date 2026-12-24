#!/usr/bin/env bash
# Vet and test only the packages affected by changed files; full run for build-level changes.
# Usage: scripts/targeted-tests.sh [--list] [changed-file ...]
# Without files, uses `git diff --name-only $BASE...HEAD` (BASE defaults to origin/main).
set -euo pipefail

list_only=0
if [ "${1:-}" = "--list" ]; then
  list_only=1
  shift
fi

cd "$(git rev-parse --show-toplevel)"

if [ "$#" -gt 0 ]; then
  changed=("$@")
else
  mapfile -d '' -t changed < <(git diff -z --name-only --no-renames "${BASE:-origin/main}...HEAD")
fi

if [ "${#changed[@]}" -eq 0 ]; then
  echo "no changed files; nothing to test"
  exit 0
fi

full_run() {
  echo "full run: $1"
  if [ "$list_only" -eq 1 ]; then
    echo "make vet test"
  else
    make vet test
  fi
  exit 0
}

module=$(go list -m)
direct=()
e2e_changed=0
for f in "${changed[@]}"; do
  case "$f" in
    go.mod | go.sum | Makefile | Dockerfile | .golangci.yml | scripts/targeted-tests.sh | .github/workflows/*)
      full_run "$f changed"
      ;;
    e2e/*)
      e2e_changed=1
      continue
      ;;
    internal/canvasdoc/app.xg)
      e2e_changed=1
      direct+=("$module/internal/canvasdoc")
      continue
      ;;
    cmd/opendocs/index.html)
      e2e_changed=1
      direct+=("$module/cmd/opendocs" "$module/internal/pagecheck")
      continue
      ;;
    cmd/opendocs/files-worker.js | cmd/opendocs/static/*)
      e2e_changed=1
      direct+=("$module/cmd/opendocs")
      continue
      ;;
    nginx.conf | docker/*)
      direct+=("$module/internal/pagecheck")
      continue
      ;;
    *.md | LICENSE | NOTICE | .gitignore | .dockerignore | .github/* | scripts/*)
      continue
      ;;
  esac
  case "$f" in
    *_test.go) ;;
    *.go) e2e_changed=1 ;;
  esac
  dir=$(dirname "$f")
  if [ ! -d "$dir" ]; then
    full_run "$f was deleted"
  fi
  if [ "$dir" = "." ]; then
    pkg="$module"
  else
    pkg="$module/$dir"
  fi
  direct+=("$pkg")
done

vet_e2e() {
  # The browser suite runs nightly (e2e.yml); a PR only type-checks it.
  go vet -tags e2e ./...
  go vet -tags e2e,experimental ./e2e/...
  go vet -tags e2e,exp_forms ./e2e/...
  go vet -tags e2e,exp_map ./e2e/...
  go vet -tags e2e,exp_textformats ./e2e/...
}

if [ "${#direct[@]}" -eq 0 ]; then
  if [ "$e2e_changed" -eq 1 ]; then
    echo "e2e files changed: vet with -tags e2e; the browser suite runs nightly"
    if [ "$list_only" -eq 0 ]; then
      vet_e2e
    fi
    exit 0
  fi
  echo "no Go-relevant changes; nothing to test"
  exit 0
fi

affected_in_graph() {
  # stdin: "pkg imports..." lines from go list; $@: directly changed packages
  awk -v seeds="$*" '
    BEGIN { n = split(seeds, s, " "); for (i = 1; i <= n; i++) hit[s[i]] = 1 }
    { pkgs[NR] = $1; for (i = 2; i <= NF; i++) imp[NR, i] = $i; nf[NR] = NF; names[$1] = NR }
    END {
      do {
        changed = 0
        for (r = 1; r <= NR; r++) {
          if (hit[pkgs[r]]) continue
          for (i = 2; i <= nf[r]; i++) if (hit[imp[r, i]]) { hit[pkgs[r]] = 1; changed = 1; break }
        }
      } while (changed)
      for (p in hit) if (hit[p] && (p in names)) print p
    }' | sort
}

graph_fmt='{{.ImportPath}} {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}'

mapfile -t native_pkgs < <(go list -f "$graph_fmt" ./... | affected_in_graph "${direct[@]}")
mapfile -t wasm_pkgs < <(GOOS=js GOARCH=wasm go list -f "$graph_fmt" ./... | affected_in_graph "${direct[@]}")

echo "changed packages: ${direct[*]}"
echo "native affected:  ${native_pkgs[*]:-none}"
echo "wasm affected:    ${wasm_pkgs[*]:-none}"

if [ "$list_only" -eq 1 ]; then
  exit 0
fi

if [ "${#native_pkgs[@]}" -gt 0 ]; then
  go vet "${native_pkgs[@]}"
  go test "${native_pkgs[@]}"
fi
if [ "$e2e_changed" -eq 1 ]; then
  vet_e2e
fi
if [ "${#wasm_pkgs[@]}" -gt 0 ]; then
  GOOS=js GOARCH=wasm go vet "${wasm_pkgs[@]}"
  GOOS=js GOARCH=wasm go vet -tags experimental "${wasm_pkgs[@]}"
  GOOS=js GOARCH=wasm go vet -tags exp_forms "${wasm_pkgs[@]}"
  GOOS=js GOARCH=wasm go vet -tags exp_map "${wasm_pkgs[@]}"
fi
