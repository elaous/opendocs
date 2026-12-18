#!/usr/bin/env bash
# Browser for the e2e suite: set CHROMIUM to this script.
# Keeps the suite off the internet; with E2E_BROWSER_LOGS=DIR, writes each browser's logs there.
set -euo pipefail

real="${CHROMIUM_REAL:-${PLAYWRIGHT_CHROMIUM:-}}"
if [ -z "$real" ] && [ -x /opt/pw-browsers/chromium ]; then
  real=/opt/pw-browsers/chromium
fi
if [ -z "$real" ]; then
  for b in chromium chromium-browser google-chrome google-chrome-stable chrome; do
    if command -v "$b" >/dev/null; then real="$(command -v "$b")"; break; fi
  done
fi
[ -n "$real" ] || { echo "no Chromium found (set CHROMIUM_REAL)" >&2; exit 1; }

args=(--host-resolver-rules="MAP api.openverse.org ~NOTFOUND, MAP redirector.gvt1.com ~NOTFOUND")
if [ -n "${E2E_BROWSER_LOGS:-}" ]; then
  mkdir -p "$E2E_BROWSER_LOGS"
  id="$(date +%s)-$$"
  args+=(--enable-logging --log-file="$E2E_BROWSER_LOGS/chromium-$id.log" --log-net-log="$E2E_BROWSER_LOGS/net-$id.json")
fi
exec "$real" "$@" "${args[@]}"
