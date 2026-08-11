#!/usr/bin/env bash
#
# ci-local.sh runs the same checks .github/workflows/ci.yml's own jobs
# run, locally and in one command -- meant for whenever GitHub Actions
# itself is unavailable (billing/rate-limited) or just to check before
# pushing, without waiting on a real CI run. Assumes the same sibling
# checkout layout go.mod's own `replace github.com/elaous/gojiberry =>
# ../gojiberry` already requires: this repo and gojiberry checked out
# next to each other, gojiberry's own directory name matching (a
# symlink is fine if a local checkout is named differently).
#
# Stages, matching ci.yml's own jobs:
#   1. gojiberry `make check` (fast-checks: generate, fmt-check, vet,
#      test, wasm-vet, lint, wasm-lint)
#   2. editor/ `make check` (this repo's own fast-checks job: build,
#      vet, gofmt, lint, test -- native + wasm)
#   3. native/ `make check` (native-tests job: build, vet, gofmt, the
#      headless-GPU test suite under Xvfb)
#   4. editor/ `make test-cdp` (e2e job's own cdp portion, unsharded --
#      see --full below for the Playwright portion too)
#
# Every stage runs even if an earlier one fails, so one run gives the
# full picture rather than stopping at the first red stage -- the
# summary table at the end is the thing to read, not the scrollback.
# Exits non-zero if anything failed.
#
# Usage:
#   ./scripts/ci-local.sh              # stages 1-4 above
#   ./scripts/ci-local.sh --full       # also editor/ `make test-e2e`
#                                       # (Playwright/bun; needs bun +
#                                       # a Chromium binary)
#   ./scripts/ci-local.sh --skip-native   # skip stage 3 (native/ needs
#                                          # Xvfb + Gio's Linux build
#                                          # deps -- see native/Makefile's
#                                          # own doc comment)
#   ./scripts/ci-local.sh --skip-cdp      # skip stage 4 (and --full's
#                                          # e2e stage, if given)

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

RUN_FULL=false
SKIP_NATIVE=false
SKIP_CDP=false

usage() {
  sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ $# -gt 0 ]; do
  case "$1" in
    --full)
      RUN_FULL=true
      shift
      ;;
    --skip-native)
      SKIP_NATIVE=true
      shift
      ;;
    --skip-cdp)
      SKIP_CDP=true
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "error: unrecognized argument: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

STAGE_NAMES=()
STAGE_RESULTS=()

# run_stage runs one stage's command, recording its own name and
# pass/fail for the summary table -- never aborts the whole script on
# failure (that's the point: every stage gets a chance to run, so a
# failure in stage 1 doesn't hide a second, unrelated failure in stage
# 3).
run_stage() {
  local name="$1"
  shift
  echo ""
  echo "=== $name ==="
  if "$@"; then
    STAGE_NAMES+=("$name")
    STAGE_RESULTS+=("PASS")
  else
    STAGE_NAMES+=("$name")
    STAGE_RESULTS+=("FAIL")
  fi
}

GOJIBERRY_DIR="$REPO_ROOT/../gojiberry"
if [ ! -d "$GOJIBERRY_DIR" ]; then
  echo "error: gojiberry not found at $GOJIBERRY_DIR (expected as a sibling checkout -- see go.mod's own replace directive)" >&2
  exit 1
fi

run_stage "gojiberry: make check" make -C "$GOJIBERRY_DIR" check

run_stage "editor: make check" make -C "$REPO_ROOT/editor" check

if $SKIP_NATIVE; then
  echo ""
  echo "=== native: make check (skipped, --skip-native) ==="
else
  run_stage "native: make check" make -C "$REPO_ROOT/native" check
fi

if $SKIP_CDP; then
  echo ""
  echo "=== editor: make test-cdp (skipped, --skip-cdp) ==="
else
  run_stage "editor: make test-cdp" make -C "$REPO_ROOT/editor" test-cdp
fi

if $RUN_FULL && ! $SKIP_CDP; then
  run_stage "editor: make test-e2e" make -C "$REPO_ROOT/editor" test-e2e
fi

echo ""
echo "=== summary ==="
overall=0
for i in "${!STAGE_NAMES[@]}"; do
  printf '%-30s %s\n' "${STAGE_NAMES[$i]}" "${STAGE_RESULTS[$i]}"
  if [ "${STAGE_RESULTS[$i]}" = "FAIL" ]; then
    overall=1
  fi
done

exit "$overall"
