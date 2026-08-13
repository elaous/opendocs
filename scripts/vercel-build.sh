#!/usr/bin/env bash
#
# vercel-build.sh is editor's own Vercel Build Command -- deploys just
# the static WASM client, none of the five gojiberry backend services
# (docker-compose.yml's own concern, not reachable from Vercel's build
# model at all: it runs a Build Command in its own managed sandbox,
# not this repo's Dockerfile/docker-compose.yml).
#
# Vercel project settings:
#   Build Command:    bash scripts/vercel-build.sh
#   Output Directory: dist
#   Root Directory:   (leave blank -- repo root)
#
# Needs one Environment Variable set in the Vercel dashboard (Project
# Settings -> Environment Variables): GOJIBERRY_GIT_TOKEN, a GitHub
# token (fine-grained, read-only, scoped to just elaous/gojiberry is
# enough) -- gojiberry is a private repo, and go.mod's own
# `replace github.com/elaous/gojiberry => ../gojiberry` directive needs
# its real source physically present, the same requirement
# docker-prep.sh (this directory) solves for a Docker build. This is
# the Vercel-native equivalent: no Docker involved, no BuildKit secret
# mount needed -- Vercel's own env vars are already build-time-only,
# never baked into a public artifact the way a Docker image layer
# would be.
#
# See docs/ROADMAP.md's "Docker container (or compose stack)" entry
# for what a full self-hosted deployment (with the backend services
# too) looks like; this script is deliberately the client-only subset
# of that.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if [ -z "${GOJIBERRY_GIT_TOKEN:-}" ]; then
	echo "error: GOJIBERRY_GIT_TOKEN is not set -- add it in Vercel's Project Settings > Environment Variables (a GitHub token with read access to elaous/gojiberry)" >&2
	exit 1
fi

# 1. Install Go -- Vercel's own build image has no Go toolchain for a
# non-Go-framework project. Cached across builds by Vercel's own build
# cache (nothing here is unusual enough to defeat that).
GO_VERSION="1.26.0"
if ! command -v go >/dev/null 2>&1; then
	echo "installing Go ${GO_VERSION}..."
	curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" -o /tmp/go.tar.gz
	tar -C /tmp -xzf /tmp/go.tar.gz
	export PATH="/tmp/go/bin:$PATH"
fi
go version

# 2. Fetch gojiberry as the sibling checkout go.mod's own replace
# directive expects -- a shallow clone is enough, this build never
# needs its git history.
echo "cloning gojiberry..."
git clone --depth 1 "https://x-access-token:${GOJIBERRY_GIT_TOKEN}@github.com/elaous/gojiberry.git" "$(dirname "$REPO_ROOT")/gojiberry"

# 3. Build the WASM client -- the same two artifacts `make wasm`
# (editor/Makefile) produces for local dev, plus the already-checked-in
# editor/index.html.
echo "building main.wasm..."
cd "$REPO_ROOT/editor"
GOOS=js GOARCH=wasm go build -o main.wasm ./cmd/opendocs
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .

# 4. Assemble the static output Vercel serves -- the same file list
# Dockerfile's own nginx stage COPYs, just into `dist/` instead of an
# nginx docroot. See index.html's own <link> tags if that list ever
# changes.
echo "assembling dist/..."
mkdir -p "$REPO_ROOT/dist"
cp index.html main.wasm wasm_exec.js fonts.css theme.css app.css "$REPO_ROOT/dist/"
cp -r assets "$REPO_ROOT/dist/assets"

echo "done: $REPO_ROOT/dist"
