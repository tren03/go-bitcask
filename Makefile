BINARY  := bin/bitcask
PKG     := ./cmd/bitcask

.PHONY: all build run test vet clean

all: build

build:
	go build -o $(BINARY) $(PKG)

run: build
	./$(BINARY)

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf bin
