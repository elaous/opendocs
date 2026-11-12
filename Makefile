SHOWCASE_DIST ?= dist/showcase
PORT ?= 8080

.PHONY: all
all: generate vet test dist

.PHONY: generate
generate:
	go tool xgc .

.PHONY: vet
vet:
	go vet ./...
	GOOS=js GOARCH=wasm go vet ./...
	GOOS=js GOARCH=wasm go vet -tags experimental ./...
	GOOS=js GOARCH=wasm go vet -tags exp_forms ./...
	GOOS=js GOARCH=wasm go vet -tags exp_map ./...
	go vet -tags e2e ./...
	go vet -tags e2e,experimental .
	go vet -tags e2e,exp_forms .
	go vet -tags e2e,exp_map .
	go vet -tags e2e,exp_textformats .

.PHONY: test
test:
	go test ./...

.PHONY: lint
lint:
	golangci-lint run ./...
	GOOS=js GOARCH=wasm golangci-lint run ./...
	GOOS=js GOARCH=wasm golangci-lint run --build-tags experimental ./...
	golangci-lint run --build-tags e2e ./...
	GOOS=js GOARCH=wasm golangci-lint run --build-tags exp_forms ./...
	GOOS=js GOARCH=wasm golangci-lint run --build-tags exp_map ./...
	golangci-lint run --build-tags e2e,experimental ./...
	golangci-lint run --build-tags e2e,exp_forms ./...
	golangci-lint run --build-tags e2e,exp_map ./...
	golangci-lint run --build-tags e2e,exp_textformats ./...

E2E_EXPERIMENTAL_RUN ?= TestFormFields|TestAFormFieldInATableCell|TestInsertAMap|TestATextFileOpensForReading
E2E_TIMEOUT ?= 75m
E2E_FLAGS ?=

.PHONY: e2e-test
e2e-test:
	@GOJIBERRY_REQUIRE_BROWSER=1 go test -tags e2e -count=1 -timeout $(E2E_TIMEOUT) $(E2E_FLAGS) .

.PHONY: e2e-test-experimental
e2e-test-experimental:
	@GOJIBERRY_REQUIRE_BROWSER=1 GOFLAGS=-tags=experimental,e2e go test -count=1 -timeout 30m $(E2E_FLAGS) -run '$(E2E_EXPERIMENTAL_RUN)' .

.PHONY: a11y-test
a11y-test:
	@GOJIBERRY_REQUIRE_BROWSER=1 go test -tags e2e -count=1 -run 'Axe|Accessib|ScreenReader|ReadingCopy|Keyboard|ArrowKeys|DialogFocus|DisplayPreferences' $(E2E_FLAGS) .

.PHONY: dist
dist:
	rm -rf dist
	mkdir -p $(SHOWCASE_DIST)
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o $(SHOWCASE_DIST)/main.wasm .
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o $(SHOWCASE_DIST)/files.wasm ./files
	cp index.html files-worker.js $(SHOWCASE_DIST)/
	cp static/* $(SHOWCASE_DIST)/
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(SHOWCASE_DIST)/wasm_exec.js
	go tool wasmdist $(SHOWCASE_DIST)

.PHONY: serve
serve: dist
	go tool wasmdist -serve localhost:$(PORT) $(SHOWCASE_DIST)

.PHONY: docker
docker:
	docker build -t opendocs .
