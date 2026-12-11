package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
	"github.com/nandonyata/simplebank/api"
	"github.com/nandonyata/simplebank/db/sqlc"
)

const (
	driverName   = "postgres"
	driverSource = "postgresql://postgres:postgres@localhost:5432/simple_bank?sslmode=disable"
	address      = "0.0.0.0:8080"
)

func main() {
	db, err := sql.Open(driverName, driverSource)
	if err != nil {
		log.Fatalf("can not connect to db. Err: %v", err)
	}
	defer db.Close()

	store := sqlc.NewStore(db)
	srv := api.NewServer(store)

	if err := srv.Start(address); err != nil {
		log.Fatalf("error starting API server. Error: %v", err)
	}
}
