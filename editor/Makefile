# OpenDocs editor dev workflow. Run `make run` for the full path from a
# clean checkout: regenerates .go from .gox, builds the WASM client,
# and serves it -- then open http://localhost:8080/.
.PHONY: run
run: generate wasm
	$(MAKE) serve

# generate assumes gojiberry is checked out as a sibling directory of
# this repo (../gojiberry) -- the same assumption go.mod's replace
# directive makes. Runs goxc first (editor/ui/*.gox -> *.gox.go) so
# genindex, which imports editor/ui, has something to build against.
.PHONY: generate
generate:
	cd ../../gojiberry && go run ./cmd/goxc ../opendocs/editor
	go run ./cmd/genindex

.PHONY: wasm
wasm:
	GOOS=js GOARCH=wasm go build -o main.wasm ./cmd/opendocs
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" .

# wasm-signin-required is task #170's own deployment-opt-in build: the
# whole app is gated behind sign-in (authgate.go's signInRequired())
# instead of the default plain `wasm` target's fully-optional sign-in.
# A real deployment choosing this needs a document server with
# /auth/* actually mounted (gojiberry/docstore's own
# GOJIBERRY_DOCSTORE_AUTH_PROVIDERS) and StorageRemoteURL pointed at
# it -- see docs/ROADMAP.md's own entry for the fuller design.
.PHONY: wasm-signin-required
wasm-signin-required:
	GOOS=js GOARCH=wasm go build -ldflags "-X github.com/elaous/opendocs/editor.requireSignInBuildFlag=1" -o main.wasm ./cmd/opendocs
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" .

# wasm-dev is wasm-signin-required's own local dev/test/CI
# counterpart: gates the app the same way, but installs a fixed,
# obviously-fake identity (authgate.go's devUser) in place of a real
# session instead of ever showing the sign-in gate -- never meant to
# reach a real deployment, kept to its own build target so "did I
# accidentally ship the bypass" stays a build-target choice, not a
# config file someone forgot to flip back.
.PHONY: wasm-dev
wasm-dev:
	GOOS=js GOARCH=wasm go build -ldflags "-X github.com/elaous/opendocs/editor.requireSignInBuildFlag=1 -X github.com/elaous/opendocs/editor.devAuthBypassBuildFlag=1" -o main.wasm ./cmd/opendocs
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" .

# wasm-minimal is task #181's own build-time feature config: a
# constrained-deployment build with the heaviest optional subsystems
# compiled out entirely (not just configured-off at runtime), via real
# Go build tags rather than wasm-signin-required/wasm-dev's own
# ldflags -- see model/exportsnapshot_docx_stub.go and
# model/hyphenation_patterns_stub.go for what each flag excludes and
# its own measured main.wasm size saving. Combine or drop tags freely
# for a deployment that only wants one: `-tags opendocs_no_docx` alone,
# say.
.PHONY: wasm-minimal
wasm-minimal:
	GOOS=js GOARCH=wasm go build -tags "opendocs_no_docx opendocs_no_hyphenation" -o main.wasm ./cmd/opendocs
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" .

.PHONY: serve
serve:
	@echo "open http://localhost:8080/"
	python3 -m http.server 8080

# serve-config is task #244's own deployment-time feature gating for
# isolated manual testing: like serve above, but through
# cmd/opendocsserver instead of python's plain http.server, so a
# features.toml (CONFIG=, default docs/features.example.toml) actually
# takes effect -- see that file's own comments for the three per-
# feature states ("none"/"hidden"/"disabled") and
# editor/featureconfig.go's own doc comment for how the client reads
# it back out.
CONFIG ?= ../docs/features.example.toml
.PHONY: serve-config
serve-config:
	@echo "open http://localhost:8080/ (feature config: $(CONFIG))"
	go run ./cmd/opendocsserver -dir . -config $(CONFIG) -addr :8080

# import-cli builds task #172's own native import CLI -- a plain
# `go build`/`go install ./cmd/import` also works, this is just a
# convenient parallel to wasm/wasm-dev above with a fixed output name.
.PHONY: import-cli
import-cli:
	go build -o import ./cmd/import

.PHONY: test test-e2e test-cdp
# Every *_test.go file in this package carries a build tag naming
# which suite it belongs to -- test (fast, no browser: pure-logic/
# config/CI-shape checks), e2e (Playwright/bun-driven, e2e/*.ts),
# or cdp (chromedp-driven, a from-scratch Go port of the same
# scenarios -- see cdptestkit_test.go's own doc comment for why
# that suite exists alongside, not instead of, e2e). None of these
# tags is the default: a bare `go test ./...` with no -tags compiles
# zero test files in this package, deliberately, so it's always
# explicit which suite (or combination, e.g. `-tags "e2e cdp"`)
# a given run means -- there's no silently-mixed-together bag of
# fast and slow tests the way an untagged split left this before.
test: generate
	go test -tags test ./...

# test-e2e drives the Playwright/bun suite (e2e/*.ts) -- needs bun,
# its e2e/node_modules/playwright install, and a Chromium binary
# (PLAYWRIGHT_CHROMIUM, or /opt/pw-browsers/chromium); skips (not
# fails) individual tests when any of those aren't available.
test-e2e: generate
	go test -tags e2e ./...

# test-cdp drives the chromedp suite -- needs only a Chromium binary
# (the same PLAYWRIGHT_CHROMIUM/pw-browsers fallback test-e2e uses),
# no bun/node/Playwright install. Runs sequentially (no t.Parallel()):
# see cdptestkit_test.go's own doc comment for why real headless
# Chromium instances contend badly under this dev environment's
# core count.
test-cdp: generate
	go test -tags cdp ./...

# lint runs golangci-lint (tracked as a go.mod tool dependency -- see
# ../go.mod's own `tool` line, added via `go get -tool`) twice: once
# against the native build, once against GOOS=js GOARCH=wasm --
# ../.golangci.yml's own doc comment explains why one pass alone can't
# see both (main.gox, and anything only it references -- including
# cmd/opendocs's own thin main package -- is invisible to a plain
# native-build type-check). The wasm pass needs a host-native
# golangci-lint binary with GOOS/GOARCH set in its own environment,
# not `go tool` directly -- `go tool` would try to cross-compile the
# linter itself into wasm and then fail to execute it (wasm isn't
# directly runnable on the host OS).
.PHONY: lint
# --build-tags "e2e cdp test": every *_test.go file in this package
# now carries one of these three tags (test/test-e2e/test-cdp above),
# none of them the default -- without this, golangci-lint's own
# untagged pass never sees the tagged files at all, and misreports
# wasmbuild_test.go's own helpers (buildWASM and friends, called only
# from tagged callers) as unused dead code.
lint:
	go tool golangci-lint run --build-tags "e2e cdp test" ./...
	go build -o /tmp/opendocs-golangci-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint
	GOOS=js GOARCH=wasm /tmp/opendocs-golangci-lint run --build-tags "e2e cdp test" ./...
	rm -f /tmp/opendocs-golangci-lint

.PHONY: clean
clean:
	rm -f main.wasm wasm_exec.js
