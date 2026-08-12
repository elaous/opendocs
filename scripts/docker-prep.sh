#!/usr/bin/env bash
#
# docker-prep.sh clones (or updates) gojiberry into the sibling
# directory ../gojiberry -- the exact layout docker-compose.yml's own
# top comment documents (build from the *parent* directory of both
# repos) and Dockerfile's own COPY gojiberry/ ./gojiberry/ step
# assumes -- so a host that doesn't already have it checked out (a
# fresh CI runner, a deploy platform's build sandbox) can still run
# the ordinary, unmodified
#
#   docker build -f opendocs/Dockerfile -t opendocs-editor ..
#   docker compose -f opendocs/docker-compose.yml up --build
#
# commands those files document, no Dockerfile/compose changes needed.
# Deliberately kept out of the Dockerfile itself: gojiberry is a
# private repo, and getting credentials to a build step is real
# complexity (BuildKit secret/ssh mounts, `--build-arg` being outright
# wrong for a credential -- it leaks into the image's own layer
# history) that a plain host-side prep step sidesteps entirely -- this
# script runs once, on the host, before `docker build` ever starts,
# and nothing it touches ends up in the image.
#
# Needs read access to gojiberry: either an ssh-agent already holding
# a deploy key (`ssh-add path/to/key` beforehand -- the common case
# for an interactive/local run), or GOJIBERRY_DEPLOY_KEY_PATH pointing
# at a private key file, which this script loads into a throwaway
# ssh-agent of its own for just this one clone/fetch (the common case
# for a non-interactive CI/deploy step, fed from whatever secret store
# it has -- GitHub Actions' own webfactory/ssh-agent action, a
# platform secret written to a temp file, etc.).
#
# Usage:
#   ./scripts/docker-prep.sh
#   GOJIBERRY_DEPLOY_KEY_PATH=/path/to/key ./scripts/docker-prep.sh
#
# Idempotent: a second run against an already-cloned ../gojiberry just
# fetches + fast-forwards main instead of re-cloning from scratch, so
# it's safe to put at the top of a build script/CI step every time.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GOJIBERRY_DIR="$(dirname "$REPO_ROOT")/gojiberry"
GOJIBERRY_URL="git@github.com:elaous/gojiberry.git"

cleanup() {
	if [ -n "${SSH_AGENT_PID:-}" ]; then
		eval "$(ssh-agent -k)" >/dev/null 2>&1 || true
	fi
}
trap cleanup EXIT

if [ -n "${GOJIBERRY_DEPLOY_KEY_PATH:-}" ]; then
	eval "$(ssh-agent -s)" >/dev/null
	ssh-add "$GOJIBERRY_DEPLOY_KEY_PATH"
fi

mkdir -p -m 0700 ~/.ssh
# github.com's own host key, pinned non-interactively -- without this,
# git's first-connection host-key prompt would hang a non-interactive
# run instead of ever reaching the clone/fetch below. Harmless to
# re-append on every run; a duplicate known_hosts line is a no-op.
ssh-keyscan -t rsa,ecdsa,ed25519 github.com >>~/.ssh/known_hosts 2>/dev/null || true

if [ -d "$GOJIBERRY_DIR/.git" ]; then
	echo "gojiberry already present at $GOJIBERRY_DIR -- fetching latest main"
	git -C "$GOJIBERRY_DIR" fetch origin main
	git -C "$GOJIBERRY_DIR" checkout main
	git -C "$GOJIBERRY_DIR" merge --ff-only origin/main
else
	echo "cloning gojiberry to $GOJIBERRY_DIR"
	git clone --depth 1 "$GOJIBERRY_URL" "$GOJIBERRY_DIR"
fi

echo "gojiberry ready at $GOJIBERRY_DIR -- now run, e.g.:"
echo "  docker compose -f $(basename "$REPO_ROOT")/docker-compose.yml up --build"
