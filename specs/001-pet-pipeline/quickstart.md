# Quickstart Guide: Pet Pipeline

**Feature**: 001-pet-pipeline
**Date**: 2026-03-09

This guide walks you through starting the Pet Pipeline from scratch, ingesting a pet record, and querying it back.

## Prerequisites

Ensure the following are installed on your machine:

| Tool | Version | Verify Command |
|------|---------|----------------|
| Go | 1.24+ | `go version` |
| Docker | 24+ | `docker --version` |
| Docker Compose | v2+ | `docker compose version` |
| curl | any | `curl --version` |

## 1. Clone and Navigate

```bash
git clone <repository-url>
cd pet-pipeline
```

## 2. Start the Full Stack

A single command starts NATS, ClickHouse, the ingestion API, and the consumer:

```bash
docker compose up --build -d
```

This will:
- Start a NATS server (port 4222) with JetStream enabled
- Start a ClickHouse server (ports 8123 and 9000) and run `init.sql` to create the `pets` table
- Build and start the Go ingestion service (port 8080) serving `POST /ingest`, `GET /pets`, and `GET /pets/{id}`
- Build and start the Go consumer which subscribes to the `PETS` stream and persists records to ClickHouse

Wait a few seconds for all services to become healthy:

```bash
docker compose ps
```

All services should show `running` (or `healthy` if health checks are configured).

## 3. Ingest a Pet

Send a pet record to the ingestion endpoint:

```bash
curl -s -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Biscuit",
    "species": "cat",
    "breed": "tabby",
    "age": 4,
    "weight_kg": 5.2
  }'
```

**Expected response** (201 Created):

```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Biscuit",
  "species": "cat",
  "breed": "tabby",
  "age": 4,
  "weight_kg": 5.2
}
```

The `id` field is a UUID assigned by the service. Save it for querying later.

## 4. Ingest More Pets

```bash
curl -s -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{"name": "Rex", "species": "dog", "breed": "labrador", "age": 7, "weight_kg": 30.5}'

curl -s -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{"name": "Nibbles", "species": "hamster", "breed": "syrian", "age": 1, "weight_kg": 0.15}'

curl -s -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{"name": "Whiskers", "species": "cat", "breed": "siamese", "age": 3, "weight_kg": 4.1}'
```

## 5. Query All Pets

Wait 1-2 seconds for the consumer to persist the records, then query:

```bash
curl -s http://localhost:8080/pets | jq .
```

**Expected response** (200 OK):

```json
[
  {
    "id": "...",
    "name": "Whiskers",
    "species": "cat",
    "breed": "siamese",
    "age": 3,
    "weight_kg": 4.1,
    "ingested_at": "2026-03-09T14:30:03Z"
  },
  {
    "id": "...",
    "name": "Nibbles",
    "species": "hamster",
    "breed": "syrian",
    "age": 1,
    "weight_kg": 0.15,
    "ingested_at": "2026-03-09T14:30:02Z"
  },
  {
    "id": "...",
    "name": "Rex",
    "species": "dog",
    "breed": "labrador",
    "age": 7,
    "weight_kg": 30.5,
    "ingested_at": "2026-03-09T14:30:01Z"
  },
  {
    "id": "...",
    "name": "Biscuit",
    "species": "cat",
    "breed": "tabby",
    "age": 4,
    "weight_kg": 5.2,
    "ingested_at": "2026-03-09T14:30:00Z"
  }
]
```

Results are ordered by `ingested_at` descending (most recent first).

## 6. Query with a Limit

```bash
curl -s "http://localhost:8080/pets?limit=2" | jq .
```

Returns only the 2 most recently ingested pets.

## 7. Filter by Species

```bash
curl -s "http://localhost:8080/pets?species=cat" | jq .
```

Returns only cats (Biscuit and Whiskers).

## 8. Query a Single Pet by ID

Use the `id` from a previous ingestion response:

```bash
curl -s http://localhost:8080/pets/<UUID> | jq .
```

Replace `<UUID>` with a real ID from step 3 or 4.

**Expected response** (200 OK):

```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Biscuit",
  "species": "cat",
  "breed": "tabby",
  "age": 4,
  "weight_kg": 5.2,
  "ingested_at": "2026-03-09T14:30:00Z"
}
```

Querying a non-existent ID returns 404:

```bash
curl -s -w "\nHTTP Status: %{http_code}\n" http://localhost:8080/pets/00000000-0000-0000-0000-000000000000
```

## 9. Test Validation (400 Bad Request)

Missing required fields:

```bash
curl -s -w "\nHTTP Status: %{http_code}\n" -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{"breed": "tabby"}'
```

**Expected**: 400 with `{"error": "name is required; species is required"}`

Empty body:

```bash
curl -s -w "\nHTTP Status: %{http_code}\n" -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{}'
```

**Expected**: 400 with `{"error": "name is required; species is required"}`

## 10. Run Tests

Unit tests (no external dependencies):

```bash
go test -race ./...
```

Integration tests (requires running containers):

```bash
go test -race -tags=integration ./...
```

## 11. Stop the Stack

```bash
docker compose down
```

To also remove stored data (ClickHouse volumes):

```bash
docker compose down -v
```

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| Connection refused on port 8080 | Go service not ready | Wait a few seconds; check `docker compose logs ingest` |
| Pets not appearing in GET /pets | Consumer lag | Wait 1-2 seconds; check `docker compose logs consumer` |
| ClickHouse connection error | ClickHouse still starting | Wait for health check; check `docker compose logs clickhouse` |
| NATS connection error | NATS not ready | Check `docker compose logs nats` |
| Schema error on query | init.sql not applied | Run `docker compose down -v && docker compose up --build -d` |

## Service Ports Summary

| Service | Port | Protocol | Purpose |
|---------|------|----------|---------|
| Go Ingestion API | 8080 | HTTP | POST /ingest, GET /pets, GET /pets/{id} |
| NATS | 4222 | TCP | Client connections |
| NATS Monitoring | 8222 | HTTP | NATS dashboard (optional) |
| ClickHouse | 8123 | HTTP | ClickHouse HTTP interface (optional) |
| ClickHouse | 9000 | TCP | ClickHouse native protocol (used by Go) |
