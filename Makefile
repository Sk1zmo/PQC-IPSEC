.PHONY: run simulate seed migrate build

run:
	go run ./cmd/server

simulate:
	go run ./cmd/simulate

seed:
	go run ./cmd/seed

migrate:
	go run ./cmd/migrate

build:
	go build ./...
