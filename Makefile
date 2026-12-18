VENV := .venv
PIP := $(VENV)/bin/pip

.PHONY: venv deps run build fmt vet clean

venv:
	python3 -m venv $(VENV)

deps: venv
	$(PIP) install -r requirements.txt

run:
	PATH="$(CURDIR)/$(VENV)/bin:$$PATH" go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

fmt:
	gofmt -w cmd internal

vet:
	go vet ./...

clean:
	rm -rf bin
