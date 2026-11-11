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

.PHONY: test
test:
	go test ./...

.PHONY: lint
lint:
	golangci-lint run ./...
	GOOS=js GOARCH=wasm golangci-lint run ./...
	GOOS=js GOARCH=wasm golangci-lint run --build-tags experimental ./...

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
