.PHONY: build test lint up down logs clean

build:
	go build ./cmd/ingest
	go build ./cmd/consumer
	go build ./cmd/loadgen

test:
	go test -race ./...

lint:
	go vet ./...

up:
	docker compose up --build -d

down:
	docker compose down -v

logs:
	docker compose logs -f

clean:
	go clean
	rm -f ingest consumer loadgen
