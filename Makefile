.PHONY: build test clean

build:
	go build -o bin/tool-mesh ./...

test:
	go test ./...

clean:
	rm -rf bin/
