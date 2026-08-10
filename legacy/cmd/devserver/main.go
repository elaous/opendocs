// Command devserver runs OnDesign over a real Gin engine against a
// Postgres database migrated by Atlas, for local development and as a
// non-Encore deployment option -- see cmd/devserver/main_test.go for
// end-to-end verification against a real running server, and the root
// README for the full picture.
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/elaous/opendocs/legacy/ondesign"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required, e.g. postgres://ondesign:ondesign@127.0.0.1:5434/ondesign?sslmode=disable")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("opening database: %v", err)
	}
	defer db.Close()

	store := ondesign.NewStore(db)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8099"
	}
	fmt.Println("listening on", addr)
	log.Fatal(newRouter(store).Run(addr))
}
