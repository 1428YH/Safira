APP_NAME := safira
BIN      := bin/$(APP_NAME)
MAIN     := ./cmd/api
MIGRATIONS := migrations

WITH_ENV := go tool godotenv

install:
	go mod download
	@command -v goose >/dev/null 2>&1 || go install github.com/pressly/goose/v3/cmd/goose@latest

build:
	go build -o $(BIN) $(MAIN)

run:
	go run $(MAIN)

start: build
	./$(BIN)

db:
	$(WITH_ENV) goose -dir $(MIGRATIONS) up

db-down:
	$(WITH_ENV) goose -dir $(MIGRATIONS) down

test:
	go test ./...

clean:
	rm -rf bin

.PHONY: install build run start db db-down test clean