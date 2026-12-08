MIGRATE := $(shell go env GOPATH)/bin/migrate
MIGRATIONS_PATH := ./migrations

.PHONY: migrate-version

migrate-version:
	$(MIGRATE) -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" version

.PHONY: migrate-up migrate-down

migrate-up:
	$(MIGRATE) -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" up

migrate-down:
	$(MIGRATE) -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" down 1


.PHONY: migrate-create

migrate-create:
	$(MIGRATE) create -ext sql -dir $(MIGRATIONS_PATH) -seq $(name)


.PHONY: test

test:
	go test ./...


.PHONY: test-race

test-race:
	go test -race ./...


.PHONY: fmt

fmt:
	go fmt ./...

.PHONY: build

build:
	go build -o bin/api ./cmd/api
	

.PHONY: run

run:
	go run ./cmd/api


.PHONY: clean

clean:
	rm -rf bin/


.PHONY: dir-database

dir-database:
	psql "$(DATABASE_URL)"