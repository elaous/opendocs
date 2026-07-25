#!/usr/bin/env bash
#
# start-ollama.sh sets up and runs a local Ollama (https://ollama.com)
# model service: starts the "ollama serve" daemon if one isn't already
# running, makes sure the chosen model is actually downloaded (a no-op
# on every run after the first -- ollama itself caches pulled models
# under its own data dir), then leaves the server running in the
# foreground so this script IS the service from the caller's own point
# of view (Ctrl+C stops it).
#
# This is the local-LLM grammar-check backend docs/ROADMAP.md's own
# "Further spell/grammar work sketched out" entry describes -- Ollama
# running on localhost:11434, callable straight from the browser (no
# API key to hold, unlike TranslateBackendURL's own hosted-service
# case) -- not attempted here beyond standing the service itself up;
# OnDesign's own client-side integration (an AppConfig field, the
# actual /api/generate call) is still open, tracked there.
#
# Model selection, in priority order:
#   1. --model NAME on the command line
#   2. $OLLAMA_MODEL in the environment (e.g. for non-interactive/CI
#      use: `OLLAMA_MODEL=mistral ./scripts/start-ollama.sh`)
#   3. an interactive checkbox-style (bash `select`) menu, if this
#      script's own stdin is a terminal
#   4. the default model ($DEFAULT_MODEL below), if none of the above
#      apply (e.g. piped/non-interactive with no override given)
#
# Usage:
#   ./scripts/start-ollama.sh              # interactive menu
#   OLLAMA_MODEL=mistral ./scripts/start-ollama.sh
#   ./scripts/start-ollama.sh --model gemma2
#   ./scripts/start-ollama.sh --check       # dry run, no side effects

set -euo pipefail

DEFAULT_MODEL="llama3.2"

# CURATED_MODELS is the interactive menu's own option list -- a small,
# deliberately curated set of well-known, reasonably-sized instruction
# -tuned models (the shape a grammar-check backend actually needs, per
# the ROADMAP entry above), not an attempt to enumerate Ollama's whole
# library. "Other (type a name)" always closes the list, so nothing
# else in Ollama's own registry is actually unreachable.
CURATED_MODELS=(
  "llama3.2"
  "llama3.2:1b"
  "mistral"
  "gemma2"
  "phi3"
)

CHECK_ONLY=false
MODEL_FLAG=""

usage() {
  # Reprints this file's own top comment block (everything from the
  # first line down to the blank line right before `set -euo
  # pipefail`), rather than a second, easily-drifting copy of the same
  # usage text -- `sed`'s own range stops at the first blank line so a
  # future edit to either one can't leave the other silently stale.
  sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ $# -gt 0 ]; do
  case "$1" in
    --model)
      MODEL_FLAG="${2:-}"
      if [ -z "$MODEL_FLAG" ]; then
        echo "error: --model needs a value" >&2
        exit 1
      fi
      shift 2
      ;;
    --check)
      CHECK_ONLY=true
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

# resolve_model prints the model name to use to stdout, following the
# priority order this file's own top comment documents. Split out from
# main() so it has no side effects of its own (no network calls, no
# process spawning) and so --check can exercise the exact same
# resolution logic a real run would.
resolve_model() {
  if [ -n "$MODEL_FLAG" ]; then
    echo "$MODEL_FLAG"
    return
  fi
  if [ -n "${OLLAMA_MODEL:-}" ]; then
    echo "$OLLAMA_MODEL"
    return
  fi
  if [ ! -t 0 ]; then
    # Not an interactive terminal (piped input, a CI job, ...) --
    # `select` below would just hang reading from whatever's on stdin,
    # so fall back to the default instead of blocking a script that
    # never meant to be prompted.
    echo "$DEFAULT_MODEL"
    return
  fi

  echo "Select a model to serve:" >&2
  local options=("${CURATED_MODELS[@]}" "Other (type a name)")
  local choice
  select choice in "${options[@]}"; do
    if [ "$choice" = "Other (type a name)" ]; then
      local custom
      read -r -p "Model name: " custom >&2
      if [ -z "$custom" ]; then
        echo "error: no model name entered" >&2
        exit 1
      fi
      echo "$custom"
      return
    elif [ -n "${choice:-}" ]; then
      echo "$choice"
      return
    fi
    echo "Not a valid choice, try again." >&2
  done
}

# ollama_ready reports (via its own exit status) whether a daemon is
# already answering on localhost:11434 -- the same "list local tags"
# endpoint `ollama list` itself calls, so this needs no extra
# permissions/state beyond what's already required to use ollama at
# all.
ollama_ready() {
  curl --silent --fail --max-time 2 http://127.0.0.1:11434/api/tags >/dev/null 2>&1
}

# model_present reports whether model is already pulled locally, by
# checking `ollama list`'s own output rather than trying to pull and
# interpreting a fast "already exists" response -- so --check can
# answer this without downloading anything, and a real run's own "Pulling
# <model>..." log line means what it says.
model_present() {
  local model="$1"
  ollama list 2>/dev/null | awk '{print $1}' | grep -qxF "$model"
}

main() {
  local model
  model="$(resolve_model)"

  if ! command -v ollama >/dev/null 2>&1; then
    echo "error: the ollama CLI isn't installed -- see https://ollama.com/download" >&2
    exit 1
  fi

  local server_already_running=false
  if ollama_ready; then
    server_already_running=true
  fi

  if $CHECK_ONLY; then
    echo "model:            $model"
    if $server_already_running; then
      echo "server:           already running (http://127.0.0.1:11434)"
    else
      echo "server:           not running -- would be started"
    fi
    if model_present "$model"; then
      echo "model downloaded: yes"
    else
      echo "model downloaded: no -- would be pulled"
    fi
    exit 0
  fi

  local started_server=false
  if $server_already_running; then
    echo "ollama server already running at http://127.0.0.1:11434"
  else
    echo "starting ollama server..."
    ollama serve &
    local server_pid=$!
    started_server=true
    # Poll rather than a fixed sleep: how long "ollama serve" takes to
    # bind its own port varies enough (cold start, disk speed, a large
    # existing model cache to index) that either a short fixed sleep
    # risks a false "not ready" or a long one wastes time on a fast
    # machine.
    local waited=0
    until ollama_ready; do
      if ! kill -0 "$server_pid" 2>/dev/null; then
        echo "error: ollama serve exited before becoming ready" >&2
        exit 1
      fi
      if [ "$waited" -ge 30 ]; then
        echo "error: ollama serve did not become ready within 30s" >&2
        exit 1
      fi
      sleep 1
      waited=$((waited + 1))
    done
    echo "ollama server ready"
  fi

  if model_present "$model"; then
    echo "model \"$model\" already downloaded"
  else
    echo "downloading model \"$model\" (first run only -- ollama caches it after this)..."
    ollama pull "$model"
  fi

  echo "ready: model \"$model\" is being served at http://127.0.0.1:11434"

  if $started_server; then
    # This script started the daemon, so it owns keeping it alive in
    # the foreground -- Ctrl+C (or any signal `wait` propagates) stops
    # it, the same "the thing that started it is what you interrupt to
    # stop it" contract every other foreground dev-server command in
    # this repo already has (e.g. `python3 -m http.server`, this repo's
    # own README).
    wait "$server_pid"
  else
    echo "(server was already running before this script started -- leaving it as-is)"
  fi
}

main
