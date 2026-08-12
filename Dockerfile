# The OpenDocs client's own container image: builds the WASM bundle
# (same three artifacts `make wasm`/`make run` -- editor/Makefile --
# produce for local dev: main.wasm, wasm_exec.js, and the already-
# checked-in editor/index.html) and serves it as static files.
#
# Build context must be the *parent* directory of both this repo and
# gojiberry, with both checked out as siblings -- e.g. from
# /home/user with /home/user/opendocs and /home/user/gojiberry both
# present, run:
#
#   docker build -f opendocs/Dockerfile -t opendocs-editor .
#
# not `docker build .` from inside opendocs itself. This mirrors
# go.mod's own `replace github.com/elaous/gojiberry => ../gojiberry`
# directive exactly: the WASM build needs gojiberry's real source
# alongside this repo's, the same layout every other command in this
# repo (`make wasm`, `go test ./...`, editor_test.go's own e2e harness)
# already assumes. See docker-compose.yml, which sets this build
# context up automatically as part of the full stack.
#
# On a host that doesn't already have gojiberry checked out next to
# this repo (a CI runner, a deploy platform's build sandbox) --
# gojiberry is a private repo, so that's a credentialed git clone, not
# something this Dockerfile takes on itself -- run
# scripts/docker-prep.sh first (needs an ssh-agent holding a deploy
# key with read access to gojiberry, or GOJIBERRY_DEPLOY_KEY_PATH
# pointing at one) to fetch it into place, then the `docker build`
# above runs completely unmodified.
#
# No `go generate`/goxc/genindex step here: editor/*.gox.go and
# editor/index.html's own GENERATED:BEGIN/END body are committed
# source, kept in sync with their *.gox inputs by this repo's own
# contribution discipline (docs/ARCHITECTURE.md) -- a container build
# from a real commit can trust them as-is, the same way it trusts any
# other checked-in generated file.
FROM golang:1.25-alpine AS build
WORKDIR /repo
COPY gojiberry/ ./gojiberry/
COPY opendocs/ ./opendocs/
WORKDIR /repo/opendocs/editor
RUN GOOS=js GOARCH=wasm go build -o main.wasm ./cmd/opendocs \
	&& cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .

# nginx's own default mime.types already maps .wasm to application/
# wasm (confirmed against the real image -- streaming
# WebAssembly.instantiateStreaming needs that exact content type, or
# wasm_exec.js falls back to the slower non-streaming path), so no
# custom nginx.conf is needed here -- just the static files in the
# default docroot, listed individually (fonts.css/theme.css/app.css,
# index.html's own three <link>s, plus assets/ they and index.html's
# own self-hosted-font <head> comment both reference) rather than a
# bare `COPY editor/ ...`, which would also publish this directory's
# real Go source. theme.css/app.css replace what used to be a single
# style.css (task: split style.css into app.css + theme.css) -- keep
# this list in sync with index.html's own <link> tags if that ever
# changes again. assets/ was missing here entirely until an earlier
# change introduced fonts.css/style.css and made it impossible not to
# notice -- a real, pre-existing gap (self-hosted fonts, task #173,
# silently 404ing in this exact image the whole time), not something
# new.
#
# conf.d/gzip.conf (below) turns on gzip for every text-ish asset this
# image serves, main.wasm included -- wasm bytecode isn't already
# compressed the way a JPEG/video is (it's still full of repeated
# opcodes/symbol patterns), so it compresses about as well as any
# other structured binary: measured on this app's own main.wasm,
# `gzip -9` alone took it from ~14.7MB to ~4.1MB, a ~72% cut nginx's
# own on-the-fly gzip gets for free on every request, no build step
# needed. text/html isn't in the default nginx.conf's own gzip_types
# unless enabled explicitly, so index.html benefits here too.
FROM nginx:alpine
COPY --from=build /repo/opendocs/editor/index.html /repo/opendocs/editor/main.wasm /repo/opendocs/editor/wasm_exec.js /repo/opendocs/editor/fonts.css /repo/opendocs/editor/theme.css /repo/opendocs/editor/app.css /usr/share/nginx/html/
COPY --from=build /repo/opendocs/editor/assets/ /usr/share/nginx/html/assets/
COPY opendocs/deploy/nginx-gzip.conf /etc/nginx/conf.d/gzip.conf
EXPOSE 80
