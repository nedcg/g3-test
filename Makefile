.PHONY: all tidy generate build test up down

all: tidy generate build test

tidy:
	go mod tidy

generate:
	# Generate mocks
	go run github.com/vektra/mockery/v2@latest
	# Generate Connect RPC
	buf generate
	# Generate SQLC models
	sqlc generate

build:
	go build -o bin/app ./cmd/app/main.go

test:
	go test -v ./...

up:
	docker-compose up --build -d

down:
	docker-compose down
