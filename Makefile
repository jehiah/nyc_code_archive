.PHONY: all fetch build test fmt clean

all: build

fetch:
	go run ./cmd/nyccode fetch

build:
	go run ./cmd/nyccode build

test:
	go test ./...

fmt:
	gofmt -w cmd internal

clean:
	rm -rf charter administrative-code rules
