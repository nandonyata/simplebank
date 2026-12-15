package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
	"github.com/nandonyata/simplebank/api"
	"github.com/nandonyata/simplebank/db/sqlc"
	"github.com/nandonyata/simplebank/util"
)

func main() {
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatalf("cannot load config. Err: %v", err)
	}

	db, err := sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatalf("cannot connect to db. Err: %v", err)
	}
	defer db.Close()

	store := sqlc.NewStore(db)
	srv, err := api.NewServer(store, config)
	if err != nil {
		log.Fatalf("cannot create new server instance. Err: %v", err)
	}

	if err := srv.Start(config.ServerAddress); err != nil {
		log.Fatalf("error starting API server. Error: %v", err)
	}
}
