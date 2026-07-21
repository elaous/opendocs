# OnDesign editor dev workflow. Run `make run` for the full path from a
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
	cd ../../gojiberry && go run ./cmd/goxc ../OnDesign/editor
	go run ./cmd/genindex

.PHONY: wasm
wasm:
	GOOS=js GOARCH=wasm go build -o main.wasm ./cmd/ondesign
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" .

.PHONY: serve
serve:
	@echo "open http://localhost:8080/"
	python3 -m http.server 8080

.PHONY: test
test: generate
	go test ./...

# lint runs golangci-lint (tracked as a go.mod tool dependency -- see
# ../go.mod's own `tool` line, added via `go get -tool`) twice: once
# against the native build, once against GOOS=js GOARCH=wasm --
# ../.golangci.yml's own doc comment explains why one pass alone can't
# see both (main.gox, and anything only it references -- including
# cmd/ondesign's own thin main package -- is invisible to a plain
# native-build type-check). The wasm pass needs a host-native
# golangci-lint binary with GOOS/GOARCH set in its own environment,
# not `go tool` directly -- `go tool` would try to cross-compile the
# linter itself into wasm and then fail to execute it (wasm isn't
# directly runnable on the host OS).
.PHONY: lint
lint:
	go tool golangci-lint run ./...
	go build -o /tmp/ondesign-golangci-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint
	GOOS=js GOARCH=wasm /tmp/ondesign-golangci-lint run ./...
	rm -f /tmp/ondesign-golangci-lint

.PHONY: clean
clean:
	rm -f main.wasm wasm_exec.js
