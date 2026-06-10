.PHONY: build test bench coverage lint clean

build:
	go build -o trace-replay ./cmd/trace-replay

test:
	go test -race ./...

bench:
	go test -bench=. ./internal/...

coverage:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1

lint:
	go vet ./...

clean:
	rm -f trace-replay coverage.out
