GOLANGCI_LINT_VERSION := $(shell cat .golangci-lint-version)

.PHONY: build run test cover lint check-go-version docker functional loadtest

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

check-go-version:
	@gomod=$$(awk '/^go /{print $$2}' go.mod); \
	image=$$(awk -F'[:@]' '/^FROM golang:/{print $$2}' Dockerfile); \
	test "$$gomod" = "$$image" || { echo "go.mod has go $$gomod but Dockerfile has golang:$$image"; exit 1; }

docker:
	docker build -t fibonacci-api .

functional: build docker
	test/functional.sh

loadtest:
	scripts/loadtest.sh
