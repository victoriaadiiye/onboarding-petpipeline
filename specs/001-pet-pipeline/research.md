# Phase 0 Research: Pet Pipeline

**Feature**: 001-pet-pipeline
**Date**: 2026-03-09
**Status**: Complete

## Research Questions and Decisions

### RQ-1: HTTP Routing Approach

**Question**: Which HTTP routing solution should the Go services use?

**Decision**: Go standard library `net/http` with `http.NewServeMux` (Go 1.22+ enhanced routing)

**Rationale**:
- Go 1.22 introduced method-based routing in the standard `ServeMux` (e.g., `mux.HandleFunc("POST /ingest", handler)`), eliminating the need for third-party routers for simple APIs.
- Go 1.24+ is the target version, so enhanced routing is fully available.
- The API surface is small (3 endpoints), so the expressiveness of `chi` or `gorilla/mux` is unnecessary.
- Zero external dependency for HTTP routing aligns with the "prefer the standard library" principle.
- Path parameters are supported via `http.Request.PathValue()` (Go 1.22+), sufficient for `GET /pets/{id}`.

**Alternatives Considered**:
- `github.com/go-chi/chi`: More expressive middleware chaining, but adds a dependency for no measurable benefit at this scale.
- `github.com/gorilla/mux`: Mature but in maintenance mode; standard library now covers the same use cases.

---

### RQ-2: NATS Client Library

**Question**: Which NATS client library should be used, and how should JetStream be configured?

**Decision**: `github.com/nats-io/nats.go` with the JetStream API

**Rationale**:
- This is the official Go client maintained by Synadia/NATS team. It is the only production-grade option.
- The JetStream API provides durable consumers with at-least-once delivery, satisfying FR-008 and SC-004.
- Stream configuration: name `PETS`, subject `pets.ingested`, retention `LimitsPolicy`, storage `FileStorage`.
- Consumer configuration: durable name `pet-persister`, deliver policy `DeliverAll`, ack policy `AckExplicit`.
- The publisher uses `js.Publish()` with acknowledgement to ensure the message is stored before returning 201 to the client.

**Stream Setup**:
```go
js.AddStream(&nats.StreamConfig{
    Name:     "PETS",
    Subjects: []string{"pets.ingested"},
    Storage:  nats.FileStorage,
})
```

**Consumer Setup**:
```go
sub, _ := js.PullSubscribe("pets.ingested", "pet-persister",
    nats.AckExplicit(),
    nats.ManualAck(),
)
```

---

### RQ-3: ClickHouse Client Library

**Question**: Which ClickHouse client library should be used?

**Decision**: `github.com/ClickHouse/clickhouse-go/v2` using the native TCP protocol (port 9000)

**Rationale**:
- This is the official ClickHouse Go driver, maintained by ClickHouse Inc.
- The native protocol (port 9000) is more efficient than the HTTP interface (port 8123) for programmatic access, supporting batch inserts and typed results.
- The driver implements the standard `database/sql` interface, but also offers a direct API for better performance and ClickHouse-specific features.
- We will use the direct API (not `database/sql`) for explicit control over batch operations and ClickHouse types.
- Connection string: `clickhouse://clickhouse:9000/default`

**Usage Pattern**:
```go
conn, _ := clickhouse.Open(&clickhouse.Options{
    Addr: []string{"clickhouse:9000"},
    Auth: clickhouse.Auth{Database: "default"},
})
```

---

### RQ-4: UUID Generation

**Question**: How should UUIDs be generated for pet records?

**Decision**: `github.com/google/uuid` for UUID v4 generation

**Rationale**:
- Lightweight, well-maintained library from Google.
- Generates cryptographically random UUID v4 values.
- The UUID is assigned in the ingestion service before publishing to NATS, ensuring idempotent message identification.
- ClickHouse stores UUIDs as its native `UUID` type (128-bit), which is compatible with standard UUID v4 string format.
- Alternative: `github.com/gofrs/uuid` is equivalent but `google/uuid` is more widely used.

---

### RQ-5: Testing Strategy

**Question**: What testing approach and tools should be used?

**Decision**: Standard `testing` package with table-driven tests, `google/go-cmp` for struct comparison, `go test -race` for all runs

**Rationale**:
- Go's built-in `testing` package is sufficient for unit and integration tests.
- Table-driven tests are idiomatic Go and provide clear, extensible test coverage for validation rules and HTTP responses.
- `google/go-cmp` provides readable diffs for struct comparisons, superior to `reflect.DeepEqual` for debugging failures.
- `go test -race` detects data races in concurrent code (publisher, consumer).
- No assertion library (testify) needed; `if got != want` with `t.Errorf` is clear and standard.
- Integration tests against real ClickHouse and NATS containers will use build tags (`//go:build integration`) and be run separately.

**Test Categories**:
| Category | Scope | Dependencies | Build Tag |
|----------|-------|-------------|-----------|
| Unit | Pet validation, handler logic | None (mocked interfaces) | (none) |
| Integration | ClickHouse repository, NATS publisher | Docker containers | `integration` |
| End-to-end | Full pipeline round-trip | Docker Compose stack | `e2e` |

---

### RQ-6: Containerisation Strategy

**Question**: How should the development environment be containerised?

**Decision**: Docker Compose with official NATS and ClickHouse images

**Rationale**:
- Docker Compose provides single-command startup (`docker compose up`), satisfying FR-015 and SC-006.
- Official images ensure compatibility and security updates.
- The Go services are built with a multi-stage Dockerfile (build stage + scratch/distroless runtime).

**Image Versions**:
| Service | Image | Port(s) |
|---------|-------|---------|
| NATS | `nats:2-alpine` | 4222 (client), 8222 (monitoring) |
| ClickHouse | `clickhouse/clickhouse-server:24-alpine` | 8123 (HTTP), 9000 (native) |
| Ingestion API | Custom Go build | 8080 |
| Consumer | Custom Go build | (no port, pull-based) |

**Startup Order**: ClickHouse and NATS start first. The Go services use health checks or retry loops to wait for dependencies. Docker Compose `depends_on` with `condition: service_healthy` ensures correct ordering.

**Schema Initialisation**: The `init.sql` file is mounted into the ClickHouse container at `/docker-entrypoint-initdb.d/` to create the `pets` table on first start.

---

### RQ-7: Go Project Layout

**Question**: How should the Go project be structured?

**Decision**: `cmd/` + `internal/` standard Go project layout

**Rationale**:
- `cmd/` contains entry points for each binary: `cmd/ingest/main.go` (HTTP server) and `cmd/consumer/main.go` (NATS consumer).
- `internal/` contains private packages that cannot be imported by external projects.
- Domain types live in `internal/pet/` and are shared by both binaries.
- Each infrastructure concern gets its own package: `internal/clickhouse/`, `internal/nats/`.
- Each handler group gets its own package: `internal/ingest/`, `internal/query/`.
- This layout follows the widely-adopted standard from the Go community and keeps package boundaries clean.

**Package Dependency Graph**:
```
cmd/ingest   --> internal/ingest   --> internal/pet
             --> internal/query    --> internal/pet
             --> internal/nats     --> internal/pet
             --> internal/clickhouse --> internal/pet

cmd/consumer --> internal/consumer --> internal/pet
             --> internal/nats
             --> internal/clickhouse --> internal/pet
```

No circular dependencies. Every package depends on `internal/pet` for the domain model. Infrastructure packages (`nats`, `clickhouse`) implement the interfaces defined in the handler packages.

---

## Dependency Summary

| Dependency | Version | Purpose |
|-----------|---------|---------|
| Go | 1.24+ | Language runtime |
| `github.com/nats-io/nats.go` | latest | NATS JetStream client |
| `github.com/ClickHouse/clickhouse-go/v2` | latest | ClickHouse native driver |
| `github.com/google/uuid` | latest | UUID v4 generation |
| `github.com/google/go-cmp` | latest | Test struct comparison (test only) |
| `nats:2-alpine` | latest 2.x | NATS server (Docker) |
| `clickhouse/clickhouse-server:24-alpine` | latest 24.x | ClickHouse server (Docker) |

## Open Questions

None. All research questions resolved.
