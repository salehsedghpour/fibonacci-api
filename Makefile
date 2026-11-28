GOLANGCI_LINT_VERSION := $(shell cat .golangci-lint-version)

.PHONY: build run test cover lint

build:
	go build -o bin/fibonacci-api ./cmd/fibonacci-api

run:
	go run ./cmd/fibonacci-api

test:
	go test -race -count=1 ./...

cover:
	go test -race -count=1 -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1

lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run
