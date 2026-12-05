.PHONY: build clean test install

BINARY=steam-tunnel
VERSION ?= 0.1.0
GIT_COMMIT=$(shell git rev-parse --short HEAD)
BUILD_DATE=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS=-ldflags "-X github.com/StreetCatRU/steam-tunnel/internal/version.Num=$(VERSION) -X github.com/StreetCatRU/steam-tunnel/internal/version.Commit=$(GIT_COMMIT) -X github.com/StreetCatRU/steam-tunnel/internal/version.Date=$(BUILD_DATE)"

build:
	go build $(LDFLAGS) -o $(BINARY).exe ./cmd/steam-tunnel

clean:
	rm -f $(BINARY).exe

test:
	go test -v ./...

install: build
	.\$(BINARY).exe install
