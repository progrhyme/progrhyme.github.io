.PHONY: all build test clean

all: build

build: clean
	go run ./cmd/sitegen

test:
	go vet ./...
	go test ./...

clean:
	rm -rf site
