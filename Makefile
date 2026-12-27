APP_NAME=go-ticket

.PHONY: run run-api run-worker build test tidy \
        docker-up docker-down migrate-up migrate-down

# Development
run: run-api

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker

# Build
build:
	mkdir -p bin
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker

# Test
test:
	go test -v -race ./...

# Dependencies
tidy:
	go mod tidy

# Docker
docker-up:
	docker compose up -d

docker-down:
	docker compose down

# Database
migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

# Code quality
fmt:
	go fmt ./...

vet:
	go vet ./...