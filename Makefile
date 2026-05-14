# Web3 Exchange Makefile
PROJECT    := exchange
VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT     := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS    := -ldflags "-X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildTime=$(BUILD_TIME)"

.PHONY: all build run test lint clean docker docker-up

all: lint test build

build:
	go build $(LDFLAGS) -o build/$(PROJECT) ./cmd/$(PROJECT)

run:
	go run $(LDFLAGS) ./cmd/$(PROJECT)

test:
	go test -race -coverprofile=coverage.out -count=1 ./...

test-cover:
	go test -race -coverprofile=coverage.out -count=1 ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	go vet ./...
	@which golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || echo "golangci-lint not installed, skipping"

docker:
	docker build -t $(PROJECT):$(VERSION) .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

clean:
	rm -rf build/ coverage.out coverage.html
