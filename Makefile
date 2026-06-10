.PHONY: build test bench coverage lint clean release-build

VERSION ?= dev
LDFLAGS := -s -w -X github.com/traffic-dev/trace-replay/internal/cli.Version=$(VERSION)

build:
	go build -ldflags "$(LDFLAGS)" -o trace-replay ./cmd/trace-replay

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
	rm -rf trace-replay coverage.out dist

release-build:
	VERSION=$(VERSION) ./scripts/build-release.sh
