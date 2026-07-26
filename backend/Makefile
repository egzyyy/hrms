.PHONY: db-up db-down migrate seed run test sqlc

db-up:
	docker compose up -d db

db-down:
	docker compose down

migrate:
	go run ./cmd/migrate

seed:
	go run ./cmd/seed

run:
	go run ./cmd/server

test:
	go test -p 1 ./...

sqlc:
	sqlc generate
