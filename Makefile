postgres:
	docker run --name postgres -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -p 5432:5432 -d postgres:16-alpine

dropdb:
	docker exec -it postgres psql -U postgres -c "DROP DATABASE IF EXISTS simple_bank;"

createdb:
	docker exec -it postgres psql -U postgres -c "CREATE DATABASE simple_bank;"

migrateup:
	migrate -path ./db/migrations/ -database "postgresql://postgres:postgres@localhost:5432/simple_bank?sslmode=disable" -verbose up

migratedown:
	migrate -path ./db/migrations/ -database "postgresql://postgres:postgres@localhost:5432/simple_bank?sslmode=disable" -verbose down

sqlc:
	sqlc generate

test:
	go test -v -cover ./...

.PHONY: postgres dropdb createdb migrateup migratedown sqlc test
