postgres:
	docker run --name postgres -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -p 5432:5432 -d postgres:16-alpine

dropdb:
	docker exec -it postgres psql -U postgres -c "DROP DATABASE IF EXISTS simple_bank;"

createdb:
	docker exec -it postgres psql -U postgres -c "CREATE DATABASE simple_bank;"

migrateup:
	migrate -path ./db/migration/ -database "postgresql://postgres:postgres@localhost:5432/simple_bank?sslmode=disable" -verbose up

migratedown:
	migrate -path ./db/migration/ -database "postgresql://postgres:postgres@localhost:5432/simple_bank?sslmode=disable" -verbose down

migrateup1:
	migrate -path ./db/migration/ -database "postgresql://postgres:postgres@localhost:5432/simple_bank?sslmode=disable" -verbose up 1

migratedown1:
	migrate -path ./db/migration/ -database "postgresql://postgres:postgres@localhost:5432/simple_bank?sslmode=disable" -verbose down 1

sqlc:
	sqlc generate

test:
	go test -coverprofile=coverage.out -v -cover ./...

server:
	go run main.go

mock:
	mockgen -destination db/mock/store.go github.com/nandonyata/simplebank/db/sqlc Store

.PHONY: postgres dropdb createdb migrateup migratedown migrateup1 migratedown1 sqlc test server mock
