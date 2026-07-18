.PHONY: build run test vet fmt

build:
	go build -o bin/gateway ./cmd/gateway

run:
	go run ./cmd/gateway -config config.yaml

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .
