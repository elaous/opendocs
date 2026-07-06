# OnDesign dev workflow. Run `make run` for the full path from a clean
# checkout: starts Postgres, applies migrations via Atlas, regenerates
# .go from .gox, and runs the Gin dev server.
#
# DATABASE_URL matches docker-compose.yml's mapped host port (5434).
DATABASE_URL := postgres://ondesign:ondesign@127.0.0.1:5434/ondesign?sslmode=disable

.PHONY: run
run: generate db-up db-migrate
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/devserver

# generate assumes gojiberry is checked out as a sibling directory of
# the OnDesign repo (../../gojiberry from here) -- the same assumption
# go.mod's replace directive makes, and the layout this repo was
# actually developed against. This package moved to legacy/ when
# OnDesign's architecture changed to the Go/buf/sqlc-based Open IDE
# rooted one directory up; see the root README.
.PHONY: generate
generate:
	cd ../../gojiberry && go run ./cmd/goxc ../OnDesign/legacy

.PHONY: db-up
db-up:
	docker compose up -d --wait

.PHONY: db-down
db-down:
	docker compose down

## atlas.hcl's "local" env carries the golang-migrate directory format
## Encore also requires (<number>_<description>.up.sql).

.PHONY: db-migrate
db-migrate:
	atlas migrate apply --env local --url "$(DATABASE_URL)"

# db-diff regenerates a migration from schema.pg.hcl after you've
# edited it, e.g. `make db-diff name=add_section_tags`.
.PHONY: db-diff
db-diff:
	atlas migrate diff --env local $(name)

.PHONY: db-status
db-status:
	atlas migrate status --env local --url "$(DATABASE_URL)"

.PHONY: test
test: generate
	DATABASE_URL="$(DATABASE_URL)" go test ./...

.PHONY: clean
clean:
	docker compose down -v
