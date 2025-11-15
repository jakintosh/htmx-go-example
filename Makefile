.PHONY: build build-daemon

build:
	go build -o example

test:
	go test ./...

run: build
	./example
