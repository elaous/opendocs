FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o /site/main.wasm ./cmd/opendocs \
 && GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o /site/files.wasm ./cmd/opendocs/files \
 && cp cmd/opendocs/index.html cmd/opendocs/files-worker.js /site/ \
 && cp cmd/opendocs/static/* /site/ \
 && cp -r cmd/opendocs/static/.well-known /site/ \
 && cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" /site/wasm_exec.js
RUN go tool wasmdist -brotli off -shell sandbox.html,boot.js /site

FROM nginx:1.29-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY nginx.conf /etc/opendocs/nginx.conf
COPY --chmod=755 docker/40-opendocs-headers.sh /docker-entrypoint.d/
COPY --from=build /site /usr/share/nginx/html
