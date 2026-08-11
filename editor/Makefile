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
# Every *_test.go file in this package that needs a real browser
# carries a build tag naming which suite it belongs to -- e2e
# (Playwright/bun-driven, e2e/*.ts) or cdp (chromedp-driven, a
# from-scratch Go port of the same scenarios -- see
# cdptestkit_test.go's own doc comment for why that suite exists
# alongside, not instead of, e2e). Neither is the default: a bare
# `go test ./...` never launches a browser, only the fast,
# dependency-free suite (pure-logic/config/CI-shape checks, no build
# tag of its own) -- the same tag-free default every other package
# in this module already used, now consistent here too. `test` below
# is a thin, explicit alias for that default run.
test: generate
	go test ./...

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
# --build-tags "e2e cdp": the e2e/cdp suites' own *_test.go files
# carry those tags and aren't part of the default build -- without
# this, golangci-lint's own untagged pass never sees them at all, and
# misreports wasmbuild_test.go's own helpers (buildWASM and friends,
# called only from tagged callers) as unused dead code.
lint:
	go tool golangci-lint run --build-tags "e2e cdp" ./...
	go build -o /tmp/opendocs-golangci-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint
	GOOS=js GOARCH=wasm /tmp/opendocs-golangci-lint run --build-tags "e2e cdp" ./...
	rm -f /tmp/opendocs-golangci-lint

.PHONY: check
# check runs everything the GitHub Actions "fast-checks" job runs, in
# the same order -- see .github/workflows/ci.yml's own fast-checks job
# for the CI-side mirror of every step below. Meant to be run locally
# when CI itself is unavailable (billing/rate-limited, or just to
# check before pushing) -- doesn't include test-cdp/test-e2e (the
# browser-driven suites, CI's own separate "e2e" job): those take
# several minutes even sharded, so they're not part of every check
# run. Use check-full below (or test-cdp/test-e2e directly) when you
# want those too.
check: generate
	go build ./...
	GOOS=js GOARCH=wasm go build ./...
	go vet ./...
	GOOS=js GOARCH=wasm go vet ./...
	@fmt_out="$$(gofmt -l .)"; \
	if [ -n "$$fmt_out" ]; then \
		echo "gofmt would reformat:"; \
		echo "$$fmt_out"; \
		exit 1; \
	fi
	$(MAKE) lint
	go test ./model/...
	go test $$(go list ./... | grep -v /model$$)

.PHONY: check-full
# check-full adds the browser-driven suites on top of check -- the
# local equivalent of CI's own fast-checks + e2e jobs combined,
# unsharded (CI splits e2e into 16 parallel shards purely for wall-
# clock/runner-contention reasons -- see .github/workflows/ci.yml's
# own e2e job doc comment; running it unsharded here is slower but no
# less correct). test-cdp first (pure Go, no bun/Playwright/network
# dependency), same ordering CI's own e2e job uses and for the same
# reason: if this is going to fail, cdp's own run says so first,
# before paying for the Playwright suite too.
check-full: check test-cdp test-e2e

.PHONY: clean
clean:
	rm -f main.wasm wasm_exec.js

# apidocs regenerates docs/api/*.txt, a plain-text `go doc -all` dump
# per package -- gojiberry's own docs/*.txt already establish this
# convention (see that repo's own docs/README.md); this mirrors it
# here. Packages built entirely from `js && wasm`-tagged files (the
# top-level editor package itself, voice/braille/translate) need
# GOOS=js GOARCH=wasm to resolve at all; the rest build natively.
.PHONY: apidocs
apidocs:
	GOOS=js GOARCH=wasm go doc -all . > ../docs/api/editor.txt
	go doc -all ./model > ../docs/api/model.txt
	go doc -all ./export > ../docs/api/export.txt
	go doc -all ./docximport > ../docs/api/docximport.txt
	go doc -all ./featureserver > ../docs/api/featureserver.txt
	go doc -all ./grammarllm > ../docs/api/grammarllm.txt
	go doc -all ./pdftext > ../docs/api/pdftext.txt
	go doc -all ./storage > ../docs/api/storage.txt
	go doc -all ./telemetry > ../docs/api/telemetry.txt
	go doc -all ./ui > ../docs/api/ui.txt
	GOOS=js GOARCH=wasm go doc -all ./voice > ../docs/api/voice.txt
	GOOS=js GOARCH=wasm go doc -all ./braille > ../docs/api/braille.txt
	GOOS=js GOARCH=wasm go doc -all ./translate > ../docs/api/translate.txt
