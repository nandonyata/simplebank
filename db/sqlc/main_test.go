package sqlc

import (
	"database/sql"
	"log"
	"os"
	"testing"

	_ "github.com/lib/pq"
)

var testQueries *Queries

const (
	driverName   = "postgres"
	driverSource = "postgresql://postgres:postgres@localhost:5432/simple_bank?sslmode=disable"
)

func TestMain(m *testing.M) {
	conn, err := sql.Open(driverName, driverSource)
	if err != nil {
		log.Fatalf("can not connect to db. Err: %v", err)
	}
	defer conn.Close()

	testQueries = New(conn)

	os.Exit(m.Run())
}
