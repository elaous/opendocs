# The OnDesign client's own container image: builds the WASM bundle
# (same three artifacts `make wasm`/`make run` -- editor/Makefile --
# produce for local dev: main.wasm, wasm_exec.js, and the already-
# checked-in editor/index.html) and serves it as static files.
#
# Build context must be the *parent* directory of both this repo and
# gojiberry, with both checked out as siblings -- e.g. from
# /home/user with /home/user/OnDesign and /home/user/gojiberry both
# present, run:
#
#   docker build -f OnDesign/Dockerfile -t ondesign-editor .
#
# not `docker build .` from inside OnDesign itself. This mirrors
# go.mod's own `replace github.com/elaous/gojiberry => ../gojiberry`
# directive exactly: the WASM build needs gojiberry's real source
# alongside this repo's, the same layout every other command in this
# repo (`make wasm`, `go test ./...`, editor_test.go's own e2e harness)
# already assumes. See docker-compose.yml, which sets this build
# context up automatically as part of the full stack.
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
COPY OnDesign/ ./OnDesign/
WORKDIR /repo/OnDesign/editor
RUN GOOS=js GOARCH=wasm go build -o main.wasm ./cmd/ondesign \
	&& cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .

# nginx's own default mime.types already maps .wasm to application/
# wasm (confirmed against the real image -- streaming
# WebAssembly.instantiateStreaming needs that exact content type, or
# wasm_exec.js falls back to the slower non-streaming path), so no
# custom nginx.conf is needed here, just the static files in the
# default docroot -- listed individually (fonts.css/style.css,
# index.html's own two <link>s, plus assets/ they and index.html's own
# self-hosted-font <head> comment both reference) rather than a bare
# `COPY editor/ ...`, which would also publish this directory's real Go
# source. assets/ was missing here entirely until this same change
# introduced fonts.css/style.css and made it impossible not to notice --
# a real, pre-existing gap (self-hosted fonts, task #173, silently
# 404ing in this exact image the whole time), not something new.
FROM nginx:alpine
COPY --from=build /repo/OnDesign/editor/index.html /repo/OnDesign/editor/main.wasm /repo/OnDesign/editor/wasm_exec.js /repo/OnDesign/editor/fonts.css /repo/OnDesign/editor/style.css /usr/share/nginx/html/
COPY --from=build /repo/OnDesign/editor/assets/ /usr/share/nginx/html/assets/
EXPOSE 80
