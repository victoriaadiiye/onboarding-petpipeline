# Implementation Plan: Pet Pipeline

**Branch**: `001-pet-pipeline` | **Date**: 2026-03-09 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-pet-pipeline/spec.md`

## Summary

Build a data ingestion pipeline for pet records consisting of three components: an HTTP ingestion service that validates and publishes pet records to NATS JetStream, a consumer that reads from the stream and persists records into ClickHouse, and a query API that reads from ClickHouse. The system uses Go's standard library `net/http` for HTTP handling, NATS JetStream for durable at-least-once messaging, and ClickHouse as the columnar data store. The entire stack runs via Docker Compose for zero-setup cold starts.

The architecture follows an event-driven pattern: the ingestion service validates incoming JSON, assigns a UUID, publishes to NATS, and returns immediately. The consumer subscribes to the NATS stream with a durable consumer, deserialises each message, and inserts into ClickHouse. The query API reads directly from ClickHouse.

## Technical Context

**Language/Version**: Go 1.24+
**Primary Dependencies**:
- `net/http` (standard library, Go 1.22+ method routing via `http.NewServeMux`)
- `github.com/nats-io/nats.go` (NATS client with JetStream API)
- `github.com/ClickHouse/clickhouse-go/v2` (ClickHouse native protocol driver)
- `github.com/google/uuid` (UUID v4 generation)
- `github.com/google/go-cmp` (test assertion diffs)

**Storage**: ClickHouse (MergeTree engine, ordered by species + ingested_at)
**Testing**: `go test -race` with table-driven tests, `google/go-cmp` for struct comparison
**Target Platform**: Docker / Linux containers (development via Docker Compose)
**Project Type**: web-service (two binaries: ingestion API + consumer)
**Performance Goals**: Pet ingestion and round-trip query within 5 seconds on cold start (SC-001)
**Constraints**: At-least-once delivery via durable NATS consumer; parameterised queries only (FR-012)
**Scale/Scope**: Single consumer instance; default list limit of 50 records; local development only

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

No constitution violations to track. The project uses a single Go module with two binaries (`cmd/ingest`, `cmd/consumer`), well within typical complexity bounds. No external frameworks are introduced beyond standard library and necessary client libraries. No repository pattern abstraction beyond a thin interface for testability.

## Project Structure

### Documentation (this feature)

```text
specs/001-pet-pipeline/
├── plan.md              # This file (implementation plan)
├── spec.md              # Feature specification (input)
├── research.md          # Phase 0: technology decisions
├── data-model.md        # Phase 1: entity definitions and schema
├── quickstart.md        # Phase 1: getting started guide
├── contracts/
│   └── api.yaml         # Phase 1: OpenAPI 3.0 contract
├── checklists/
│   └── requirements.md  # Spec quality checklist
└── tasks.md             # Phase 2 output (created by /speckit.tasks)
```

### Source Code (repository root)

```text
pet-pipeline/
├── cmd/
│   ├── ingest/
│   │   └── main.go              # Ingestion HTTP service entry point
│   └── consumer/
│       └── main.go              # NATS consumer entry point
├── internal/
│   ├── pet/
│   │   ├── pet.go               # Pet domain model + validation
│   │   └── pet_test.go          # Pet validation unit tests
│   ├── ingest/
│   │   ├── handler.go           # POST /ingest HTTP handler
│   │   └── handler_test.go      # Ingestion handler tests
│   ├── query/
│   │   ├── handler.go           # GET /pets, GET /pets/{id} handlers
│   │   └── handler_test.go      # Query handler tests
│   ├── consumer/
│   │   ├── consumer.go          # NATS message consumer logic
│   │   └── consumer_test.go     # Consumer unit tests
│   ├── clickhouse/
│   │   ├── repository.go        # ClickHouse read/write operations
│   │   └── repository_test.go   # Repository tests (integration)
│   └── nats/
│       ├── publisher.go         # NATS JetStream publisher wrapper
│       └── publisher_test.go    # Publisher tests
├── docker-compose.yml           # Full stack: NATS, ClickHouse, Go services
├── Dockerfile                   # Multi-stage Go build
├── go.mod                       # Go module definition
├── go.sum                       # Dependency checksums
├── init.sql                     # ClickHouse schema initialisation
└── Makefile                     # Common tasks (build, test, lint, up, down)
```

**Structure Decision**: Standard Go project layout with `cmd/` for entry points and `internal/` for private packages. Two binaries share domain types from `internal/pet`. The ingestion service and query API run in the same binary (`cmd/ingest/main.go`) since they share the same HTTP server. The consumer runs as a separate binary (`cmd/consumer/main.go`) to allow independent scaling and restart.

## Dependency Interfaces (for TDD)

The following small interfaces enable dependency injection and testability:

```go
// internal/pet/pet.go - no interfaces, just the domain type and Validate()

// internal/ingest/handler.go
type Publisher interface {
    Publish(ctx context.Context, pet pet.Pet) error
}

// internal/query/handler.go
type PetReader interface {
    List(ctx context.Context, species string, limit int) ([]pet.Pet, error)
    GetByID(ctx context.Context, id string) (pet.Pet, error)
}

// internal/consumer/consumer.go
type PetWriter interface {
    Insert(ctx context.Context, p pet.Pet) error
}
```

## Complexity Tracking

No constitution violations to justify. The design stays within standard Go idioms:
- Two binaries in one module (common Go pattern)
- Small interfaces (1-2 methods each) for dependency injection
- No ORM, no framework, no code generation
- Standard library HTTP routing (Go 1.22+)
