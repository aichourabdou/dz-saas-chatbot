.PHONY: run build fmt vet deps clean

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

fmt:
	gofmt -w cmd internal

vet:
	go vet ./...

deps:
	pip install -r requirements.txt

clean:
	rm -rf bin
