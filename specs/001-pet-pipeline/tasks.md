# Task List: Pet Pipeline

**Feature**: 001-pet-pipeline
**Generated**: 2026-03-09
**Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md) | **Data Model**: [data-model.md](./data-model.md) | **API Contract**: [contracts/api.yaml](./contracts/api.yaml)

## Implementation Strategy

**Approach**: MVP-first, layered by user story priority. Each phase completes a vertical slice of functionality that can be independently validated before moving on.

1. **Setup** -- Scaffolding that has zero business logic but enables everything else.
2. **Foundational** -- The Pet domain model used by every package in the system.
3. **US1 + US5 (P1)** -- The core write path (ingest, publish, consume, persist) plus Docker Compose cold-start. These two P1 stories are inseparable: US5 validates that US1 works end-to-end.
4. **US2 + US3 (P2)** -- The read path. Query handlers and ClickHouse read repository. Completes the round-trip.
5. **US4 (P3)** -- Species filter enhancement on the list endpoint.
6. **Polish** -- README quickstart and final validation.

**TDD discipline**: Within every user story phase, the test file is always written before its corresponding implementation file. The test must fail (Red), then the minimum code is written to pass (Green), then refactored if needed.

## Dependency Graph

```text
Phase 1: Setup
  T001 ─── go.mod
  T002 ─── docker-compose.yml
  T003 ─── init.sql
  T004 ─── Dockerfile
  T005 ─── Makefile
  All of T001..T005 are parallelizable (independent files, no code deps)

Phase 2: Foundational (depends on T001)
  T006 ─── internal/pet/pet_test.go     (test first)
  T007 ─── internal/pet/pet.go          (depends on T006)

Phase 3: US1 + US5 — Core Write Path (depends on T007)
  ┌─ T008 ─ internal/nats/publisher_test.go        ─┐
  │  T009 ─ internal/nats/publisher.go   (dep T008)  │ parallelizable
  ├─ T010 ─ internal/ingest/handler_test.go        ─┤ with
  │  T011 ─ internal/ingest/handler.go   (dep T010)  │ T012..T015
  ├─ T012 ─ internal/clickhouse/repository_test.go ─┤
  │  T013 ─ internal/clickhouse/repository.go (dep T012) │
  ├─ T014 ─ internal/consumer/consumer_test.go     ─┤
  │  T015 ─ internal/consumer/consumer.go (dep T014) │
  └──────────────────────────────────────────────────┘
  T016 ─── cmd/ingest/main.go      (depends on T009, T011)
  T017 ─── cmd/consumer/main.go    (depends on T013, T015)
  T018 ─── Docker Compose smoke test (depends on T002..T005, T016, T017)

Phase 4: US2 + US3 — Read Path (depends on T013)
  T019 ─── internal/query/handler_test.go   (test first)
  T020 ─── internal/query/handler.go        (depends on T019)
  T021 ─── Wire query routes into cmd/ingest/main.go (depends on T020)
  T022 ─── ClickHouse repository read methods tests (depends on T013)
  T023 ─── ClickHouse repository read methods impl  (depends on T022)

Phase 5: US4 — Species Filter (depends on T020, T023)
  T024 ─── Extend query handler test for species filter
  T025 ─── Extend query handler for species filter   (depends on T024)
  T026 ─── Extend repository test for species filter
  T027 ─── Extend repository for species filter      (depends on T026)

Phase 6: Polish (depends on all previous)
  T028 ─── End-to-end round-trip test script
  T029 ─── README quickstart documentation
```

## Parallel Execution Guide

Tasks marked `[P]` can be worked on simultaneously by independent agents or in parallel branches. Within a phase, parallelizable groups share no file dependencies.

**Phase 1** -- All five tasks (T001-T005) are fully parallel.

**Phase 3** -- The four test/impl pairs can be developed in parallel since each pair lives in its own package and depends only on `internal/pet`:
- Agent A: T008 + T009 (nats publisher)
- Agent B: T010 + T011 (ingest handler)
- Agent C: T012 + T013 (clickhouse repository write)
- Agent D: T014 + T015 (consumer)

**Phase 4** -- T019+T020 (query handler) and T022+T023 (repository read methods) can run in parallel.

**Phase 5** -- T024+T025 (handler filter) and T026+T027 (repository filter) can run in parallel.

---

## Phase 1: Setup

These tasks create the project scaffolding. No business logic. All are independent and parallelizable.

- [x] T001 [P] Initialise Go module at `go.mod` — run `go mod init` for the pet-pipeline module, add dependencies: `github.com/nats-io/nats.go`, `github.com/ClickHouse/clickhouse-go/v2`, `github.com/google/uuid`, `github.com/google/go-cmp` (test only). Target Go 1.24+.

- [x] T002 [P] Create `docker-compose.yml` — define four services: `nats` (image `nats:2-alpine`, ports 4222/8222, `--jetstream` flag, healthcheck), `clickhouse` (image `clickhouse/clickhouse-server:24-alpine`, ports 8123/9000, mount `init.sql` to `/docker-entrypoint-initdb.d/`, healthcheck), `ingest` (build from Dockerfile, target `ingest`, port 8080, `depends_on` nats+clickhouse with `condition: service_healthy`), `consumer` (build from Dockerfile, target `consumer`, `depends_on` nats+clickhouse with `condition: service_healthy`). Environment variables: `NATS_URL`, `CLICKHOUSE_ADDR`.

- [x] T003 [P] Create `init.sql` — ClickHouse schema initialisation script with the `CREATE TABLE IF NOT EXISTS pets` statement from data-model.md (MergeTree engine, `ORDER BY (species, ingested_at)`, columns: `id UUID`, `name String`, `species LowCardinality(String)`, `breed String`, `age UInt8`, `weight_kg Float32`, `ingested_at DateTime DEFAULT now()`).

- [x] T004 [P] Create `Dockerfile` — multi-stage build. Build stage: `golang:1.24-alpine`, copy `go.mod`/`go.sum`, `go mod download`, copy source, build both binaries (`cmd/ingest`, `cmd/consumer`). Runtime stage(s): `alpine:3` (or `gcr.io/distroless/static-debian12`), copy binary, set entrypoint. Use build targets or separate stages so docker-compose can build each service.

- [x] T005 [P] Create `Makefile` — targets: `build` (go build both binaries), `test` (go test -race ./...), `lint` (go vet ./...), `up` (docker compose up --build -d), `down` (docker compose down -v), `logs` (docker compose logs -f), `clean` (go clean, remove binaries).

### Phase 1 Checkpoint

**Validate**: Run `go mod tidy` to confirm `go.mod` is valid. Run `docker compose config` to confirm `docker-compose.yml` is syntactically valid. Verify `init.sql` is well-formed SQL. Verify `Dockerfile` syntax with `docker build --check .` (or just confirm it parses). Run `make test` (should pass vacuously with no test files yet).

---

## Phase 2: Foundational — Pet Domain Model

The Pet struct and its `Validate()` method are used by every other package. This must be completed before any user story work.

- [x] T006 Write failing tests in `internal/pet/pet_test.go` — table-driven tests for `Pet.Validate()` covering: (1) valid pet with all fields passes, (2) valid pet with only required fields passes (optional fields zero-valued), (3) empty name returns error containing `"name is required"`, (4) empty species returns error containing `"species is required"`, (5) whitespace-only name returns error, (6) whitespace-only species returns error, (7) both name and species missing returns error containing both messages joined by `"; "`, (8) negative weight_kg returns error containing `"weight_kg must not be negative"`, (9) zero weight_kg passes. Use `go-cmp` where appropriate for struct comparisons.

- [x] T007 Implement Pet domain model in `internal/pet/pet.go` — define the `Pet` struct with JSON tags matching the API contract (`id`, `name`, `species`, `breed`, `age`, `weight_kg`, `ingested_at`). Implement `Validate()` method per data-model.md: check `strings.TrimSpace(Name)` non-empty, `strings.TrimSpace(Species)` non-empty, `WeightKg >= 0`. Collect all errors and join with `"; "`. Run `go test -race ./internal/pet/` — all T006 tests must pass.

### Phase 2 Checkpoint

**Validate**: `go test -race ./internal/pet/` passes. `go vet ./internal/pet/` has no warnings. The Pet struct JSON serialisation matches the API contract schema.

---

## Phase 3: US1 + US5 — Core Write Path (Priority P1)

This phase implements the full ingestion pipeline: HTTP handler -> NATS publish -> consumer -> ClickHouse insert. The test/implementation pairs within this phase are parallelizable across packages.

### NATS Publisher

- [x] T008 [P] [US1] Write failing tests in `internal/nats/publisher_test.go` — test the `Publisher` struct's `Publish(ctx, pet)` method. Since NATS is an external dependency, these tests should verify: (1) that `Publish` serialises the Pet to JSON and publishes to subject `pets.ingested`, (2) that `Publish` returns an error when the JetStream publish fails. Use a test helper or mock for the JetStream API if possible (the nats.go library provides `natsserver` test helpers, or use an interface wrapper). If full unit testing is impractical without a running NATS, write integration-tagged tests (`//go:build integration`) that connect to a real NATS instance. At minimum, confirm the function signature compiles and the Publisher struct satisfies the `ingest.Publisher` interface.

- [x] T009 [P] [US1] Implement NATS publisher in `internal/nats/publisher.go` — define `Publisher` struct holding a `nats.JetStreamContext`. Implement `Publish(ctx context.Context, p pet.Pet) error`: marshal Pet to JSON, call `js.Publish("pets.ingested", data)`, return any error. Add a constructor `NewPublisher(js nats.JetStreamContext) *Publisher`. Add a helper `EnsureStream(js nats.JetStreamContext) error` that calls `js.AddStream` with config: name `PETS`, subjects `["pets.ingested"]`, storage `FileStorage`. Run tests from T008 — they must pass.

### Ingest HTTP Handler

- [x] T010 [P] [US1] Write failing tests in `internal/ingest/handler_test.go` — define `Publisher` interface in the ingest package. Create a `mockPublisher` implementing it. Table-driven tests using `httptest.NewRecorder` and `httptest.NewRequest` for `Handler.ServeHTTP`: (1) valid pet JSON returns 201 with response body containing `"id"` field (UUID format), `"name"`, `"species"`, (2) valid pet with only required fields returns 201, (3) empty body returns 400 with `{"error": "..."}`, (4) missing name returns 400, (5) missing species returns 400, (6) negative weight returns 400, (7) publisher error returns 500 with `{"error": "failed to publish message"}`, (8) response Content-Type is `application/json`, (9) the mock publisher receives the Pet with a non-empty ID (UUID assigned by handler).

- [x] T011 [P] [US1] Implement ingest handler in `internal/ingest/handler.go` — define `Publisher` interface with `Publish(ctx, pet) error`. Define `Handler` struct holding a `Publisher`. Implement `ServeHTTP(w, r)`: decode JSON body into `pet.Pet`, call `Validate()` (400 on error), assign `uuid.New().String()` to `ID`, call `publisher.Publish()` (500 on error), respond 201 with JSON-encoded pet (excluding `ingested_at`). Set `Content-Type: application/json`. Run tests from T010 — all must pass.

### ClickHouse Repository (Write Path)

- [x] T012 [P] [US1] Write failing tests in `internal/clickhouse/repository_test.go` — these are integration tests (`//go:build integration`). Test `Repository.Insert(ctx, pet)`: (1) insert a valid Pet, then query it back by ID and confirm all fields match, (2) insert a pet with only required fields (optional fields zero-valued) and confirm it persists correctly, (3) inserting two pets with different IDs both persist. Requires a running ClickHouse instance (use the Docker Compose ClickHouse service). Use `go-cmp` for struct comparison. Add a test helper to connect to ClickHouse and clean the table between tests.

- [x] T013 [P] [US1] Implement ClickHouse repository (write) in `internal/clickhouse/repository.go` — define `Repository` struct holding a `clickhouse.Conn`. Add constructor `NewRepository(conn clickhouse.Conn) *Repository`. Implement `Insert(ctx context.Context, p pet.Pet) error`: execute parameterised INSERT query per data-model.md. All values must use parameters, no string interpolation (FR-012). Run integration tests from T012 — they must pass.

### Consumer

- [x] T014 [P] [US1] Write failing tests in `internal/consumer/consumer_test.go` — define `PetWriter` interface. Create a `mockWriter` that records calls. Tests for `Consumer.handleMessage(data []byte)` or equivalent: (1) valid JSON pet is deserialised and passed to `PetWriter.Insert`, (2) invalid JSON returns an error (message should be nacked), (3) `PetWriter.Insert` failure returns an error (message should be nacked/retried). Test that the consumer logs insert failures (FR-014). These are unit tests using mocks, not integration tests.

- [x] T015 [P] [US1] Implement consumer in `internal/consumer/consumer.go` — define `PetWriter` interface with `Insert(ctx, pet) error`. Define `Consumer` struct holding a `PetWriter` and a logger. Implement `Run(ctx context.Context, sub *nats.Subscription) error`: loop pulling messages from the subscription, unmarshal JSON to `pet.Pet`, call `writer.Insert()`, ack on success, log and nack on failure. Use `context.Context` for graceful shutdown. Run tests from T014 — all must pass.

### Entry Points

- [x] T016 [US1] Wire up ingestion service in `cmd/ingest/main.go` — read `NATS_URL` and `CLICKHOUSE_ADDR` from environment (with sensible defaults: `nats://localhost:4222`, `localhost:9000`). Connect to NATS, obtain JetStream context, call `EnsureStream`. Create `nats.Publisher`. Create `ingest.Handler` with the publisher. Register `POST /ingest` on `http.NewServeMux`. Start HTTP server on `:8080` with graceful shutdown on SIGINT/SIGTERM. (Query routes are wired in Phase 4, T021.)

- [x] T017 [US1] Wire up consumer service in `cmd/consumer/main.go` — read `NATS_URL` and `CLICKHOUSE_ADDR` from environment. Connect to NATS, obtain JetStream context, call `EnsureStream`. Connect to ClickHouse, create `clickhouse.Repository`. Create `consumer.Consumer` with the repository. Subscribe to `pets.ingested` with durable consumer name `pet-persister`, ack policy explicit. Call `consumer.Run()`. Handle SIGINT/SIGTERM for graceful shutdown.

### Docker Compose Full Stack (US5)

- [x] T018 [US5] Docker Compose cold-start validation — run `docker compose down -v && docker compose up --build -d`. Wait for all services to be healthy. POST a test pet via `curl -X POST http://localhost:8080/ingest -H "Content-Type: application/json" -d '{"name":"Biscuit","species":"cat","breed":"tabby","age":4,"weight_kg":5.2}'`. Confirm 201 response with UUID. Wait 2 seconds. Query ClickHouse directly (via `docker compose exec clickhouse clickhouse-client -q "SELECT * FROM pets"`) to confirm the record was persisted. This validates US1 end-to-end and US5 cold-start.

### Phase 3 Checkpoint

**Validate US1**: POST a pet to `/ingest`, receive 201 with an ID. Within 5 seconds, the record appears in ClickHouse. POST an invalid pet (missing name), receive 400. Stop NATS before POSTing, receive 500.

**Validate US5**: From a clean state (`docker compose down -v`), run `docker compose up --build`. All four services start without errors. The ingestion round-trip from the US1 validation above works on this cold-started stack within 5 seconds (SC-001).

---

## Phase 4: US2 + US3 — Query Endpoints (Priority P2)

The read path. Query handler reads from ClickHouse via the `PetReader` interface. The handler and repository read methods can be developed in parallel.

### ClickHouse Repository (Read Path)

- [x] T022 [P] [US2] [US3] Write failing tests for read methods in `internal/clickhouse/repository_test.go` — extend the integration test file. Tests for `Repository.List(ctx, species, limit)`: (1) returns all pets ordered by `ingested_at DESC`, (2) respects `limit` parameter, (3) returns empty slice (not nil) when no pets exist, (4) default/fallback limit behaviour (limit <= 0 treated as 50). Tests for `Repository.GetByID(ctx, id)`: (1) returns the correct pet for a known ID, (2) returns an appropriate error for a non-existent ID (so the handler can map to 404). Insert test fixtures before each test.

- [x] T023 [P] [US2] [US3] Implement read methods in `internal/clickhouse/repository.go` — add `List(ctx context.Context, species string, limit int) ([]pet.Pet, error)`: if `limit <= 0`, default to 50. Build the SELECT query with `ORDER BY ingested_at DESC LIMIT ?`. For now, ignore the `species` parameter (US4 adds it). Return `[]pet.Pet{}` (not nil) for empty results. Add `GetByID(ctx context.Context, id string) (pet.Pet, error)`: SELECT by UUID, return a sentinel or distinguishable error if no rows found. All queries must be parameterised (FR-012). Run integration tests from T022 — all must pass.

### Query HTTP Handler

- [x] T019 [P] [US2] [US3] Write failing tests in `internal/query/handler_test.go` — define `PetReader` interface in the query package. Create a `mockReader`. Table-driven tests using `httptest` for two routes: **GET /pets**: (1) returns 200 with JSON array of pets, (2) returns 200 with empty array `[]` when no pets, (3) respects `?limit=N` query parameter, (4) defaults limit to 50 when not provided, (5) treats `limit=0` and `limit=-1` as default 50. **GET /pets/{id}**: (1) returns 200 with pet JSON for known ID, (2) returns 404 with `{"error":"pet not found"}` for unknown ID, (3) response Content-Type is `application/json`.

- [x] T020 [P] [US2] [US3] Implement query handler in `internal/query/handler.go` — define `PetReader` interface with `List(ctx, species, limit) ([]pet.Pet, error)` and `GetByID(ctx, id) (pet.Pet, error)`. Define `Handler` struct holding a `PetReader`. Implement `HandleList(w, r)`: parse `limit` query param (default 50, fallback on parse error or <= 0), parse `species` query param (empty string = no filter), call `reader.List()`, respond 200 with JSON array. Implement `HandleGetByID(w, r)`: extract `{id}` path value via `r.PathValue("id")`, call `reader.GetByID()`, respond 200 or 404. Run tests from T019 — all must pass.

### Wire Query Routes

- [x] T021 [US2] [US3] Wire query routes into `cmd/ingest/main.go` — connect to ClickHouse in the ingest service, create `clickhouse.Repository`, create `query.Handler`. Register `GET /pets` mapped to `HandleList` and `GET /pets/{id}` mapped to `HandleGetByID` on the existing ServeMux. The ingest service now serves both write and read endpoints.

### Phase 4 Checkpoint

**Validate US2**: Ingest 3 pets. `GET /pets` returns all 3 ordered by ingestion time descending. `GET /pets?limit=1` returns exactly 1. `GET /pets` with no data returns `[]`.

**Validate US3**: Ingest a pet, capture the returned ID. `GET /pets/{id}` returns that exact pet. `GET /pets/00000000-0000-0000-0000-000000000000` returns 404 with `{"error":"pet not found"}`.

---

## Phase 5: US4 — Species Filter (Priority P3)

Enhancement on the list endpoint. Extends the existing handler and repository.

### Query Handler Filter

- [x] T024 [P] [US4] Extend tests in `internal/query/handler_test.go` — add test cases: (1) `GET /pets?species=cat` passes `species="cat"` to the mock reader, (2) `GET /pets` without species param passes empty string to mock reader, (3) `GET /pets?species=parrot` with no matching pets returns `[]`.

- [x] T025 [P] [US4] Verify/extend query handler in `internal/query/handler.go` — confirm that `HandleList` already parses the `species` query param and passes it to `reader.List()`. If not already implemented in T020, add the parsing. Run tests from T024 — all must pass.

### Repository Filter

- [x] T026 [P] [US4] Extend tests in `internal/clickhouse/repository_test.go` — add integration test cases for `List` with species filter: (1) insert cats, dogs, hamsters; list with `species="cat"` returns only cats, (2) list with `species=""` returns all species, (3) list with `species="parrot"` (non-existent) returns empty slice.

- [x] T027 [P] [US4] Extend `List` in `internal/clickhouse/repository.go` — when `species` is non-empty, add `WHERE species = ?` clause to the SELECT query using a parameterised value (FR-012, no string interpolation). When `species` is empty, omit the WHERE clause. Run integration tests from T026 — all must pass.

### Phase 5 Checkpoint

**Validate US4**: Ingest pets of species cat, dog, and hamster. `GET /pets?species=cat` returns only cats. `GET /pets?species=parrot` returns `[]`. `GET /pets` (no filter) returns all pets.

---

## Phase 6: Polish

- [x] T028 Write end-to-end test script — create a test script (shell or Go test with `//go:build e2e` tag) that: (1) waits for services to be healthy, (2) POSTs 3 pets of different species, (3) GETs `/pets` and asserts count == 3, (4) GETs `/pets/{id}` for each and asserts fields match, (5) GETs `/pets?species=cat` and asserts only cats returned, (6) POSTs an invalid pet and asserts 400. This is the full acceptance test covering US1-US5.

- [x] T029 Write quickstart documentation in `README.md` at the project root — prerequisites (Docker, Go 1.24+), `docker compose up --build` to start, example curl commands for ingest and query, `docker compose down -v` to clean up. Keep it concise.

### Phase 6 Checkpoint

**Validate**: A new user can clone the repo, run `docker compose up --build`, and execute the e2e test script successfully. All acceptance scenarios from spec.md pass.

---

## Summary

| Phase | Tasks | Parallelizable | User Stories |
|-------|-------|---------------|-------------|
| 1. Setup | T001-T005 | All 5 | -- |
| 2. Foundational | T006-T007 | None (sequential TDD) | -- |
| 3. US1 + US5 | T008-T018 | T008-T015 (4 pairs) | US1, US5 |
| 4. US2 + US3 | T019-T023 | T019+T020 / T022+T023 | US2, US3 |
| 5. US4 | T024-T027 | T024+T025 / T026+T027 | US4 |
| 6. Polish | T028-T029 | None | All |
| **Total** | **29 tasks** | | |
