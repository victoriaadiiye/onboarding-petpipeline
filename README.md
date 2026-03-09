# Pet Pipeline

A data ingestion pipeline for pet records. Accepts pet data via HTTP, publishes to NATS JetStream, consumes into ClickHouse, and exposes a query API.

```
POST /ingest ──▶ Go Service ──▶ NATS JetStream ──▶ Consumer ──▶ ClickHouse
                                                                     │
                                                       GET /pets ◀───┘
                                                   GET /pets/{id} ◀──┘
```

## Prerequisites

- Docker 24+ with Docker Compose v2+
- Go 1.24+ (for local development)

## Quick Start

```bash
# Start the full stack
docker compose up --build -d

# Ingest a pet
curl -s -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{"name":"Biscuit","species":"cat","breed":"tabby","age":4,"weight_kg":5.2}'

# List all pets
curl -s http://localhost:8080/pets | jq

# List with limit
curl -s "http://localhost:8080/pets?limit=2" | jq

# Filter by species
curl -s "http://localhost:8080/pets?species=cat" | jq

# Get by ID (use an id from the ingest response)
curl -s http://localhost:8080/pets/<id> | jq

# Tear down
docker compose down -v
```

## Development

```bash
# Run unit tests
make test

# Build binaries
make build

# Lint
make lint

# Run integration tests (requires running ClickHouse on localhost:9000)
go test -race -tags integration ./internal/clickhouse/
```

## Ports

| Service    | Port |
|------------|------|
| Ingest API | 8080 |
| NATS       | 4222 |
| ClickHouse | 8123 (HTTP), 9000 (native) |
