.PHONY: build run dev clean test

build:
	go build -o bin/server ./cmd/server

run: build
	./bin/server

dev:
	go run ./cmd/server

clean:
	rm -rf bin/

test:
	go test -v ./...

deps:
	go mod download
	go mod tidy
