# Tasks: Load Generator

**Input**: Design documents from `/specs/002-load-generator/`
**Prerequisites**: plan.md (required), spec.md (required)

## Phase 1: Setup

**Purpose**: Project structure and entry point skeleton

- [x] T001 [US1] Create `cmd/loadgen/main.go` with flag parsing (`--count`, `--rate`, `--workers`, `--url`, `--dry-run`) and usage message
- [x] T002 [US1] Create `internal/loadgen/` package directory

**Checkpoint**: `go build ./cmd/loadgen` compiles, `./loadgen --help` prints usage

---

## Phase 2: US1 - Generate Load at a Fixed Rate (P1) — MVP

**Goal**: Single-worker load generation with rate limiting and summary output

### Tests first

- [x] T003 [US1] Write `internal/loadgen/generator_test.go` — test that `Generate()` returns valid `pet.Pet` with non-empty name/species/breed, age 0-20, weight 0.1-50.0
- [x] T004 [US1] Write `internal/loadgen/summary_test.go` — test percentile calculation (p50/p95/p99) with known inputs, test formatting output
- [x] T005 [US1] Write `internal/loadgen/sender_test.go` — test `HTTPSender.Send()` against `httptest.Server`, test error/timeout handling
- [x] T006 [US1] Write `internal/loadgen/runner_test.go` — test `Run()` with mock sender: correct count, context cancellation stops work

### Implementation

- [x] T007 [P] [US1] Implement `internal/loadgen/generator.go` — `Generate() pet.Pet` with randomised fields from predefined lists
- [x] T008 [P] [US1] Implement `internal/loadgen/summary.go` — `Summary` struct, `Compute([]Result) Summary`, `String()` method with p50/p95/p99
- [x] T009 [US1] Implement `internal/loadgen/sender.go` — `HTTPSender` struct implementing `Sender` interface, `Send(ctx, pet) Result`
- [x] T010 [US1] Implement `internal/loadgen/runner.go` — `Config` struct, `Run(ctx, Config, Sender) (Summary, error)` with single-worker rate-limited loop
- [x] T011 [US1] Wire up `cmd/loadgen/main.go` — parse flags, create sender, call `Run()`, print summary, handle signals with `signal.NotifyContext`

**Checkpoint**: `./loadgen --count 100 --rate 10 --url http://localhost:8180/ingest` sends 100 records and prints a summary

---

## Phase 3: US2 - Parallel Workers (P2)

**Goal**: Multi-worker concurrency with even work distribution

- [x] T012 [US2] Add test cases to `runner_test.go` — verify `--workers N` distributes count evenly, all workers contribute results
- [x] T013 [US2] Extend `Run()` in `runner.go` — spawn N worker goroutines, each with its own rate limiter, merge results via channel

**Checkpoint**: `./loadgen --count 200 --workers 4 --rate 10` distributes 50 records per worker

---

## Phase 4: US3 - Dry Run Mode (P3)

**Goal**: Print generated payloads without sending HTTP requests

- [x] T014 [US3] Write test for `DryRunSender` — verify it prints JSON to a writer and returns a zero-latency success result
- [x] T015 [US3] Implement `DryRunSender` in `sender.go` — prints pet JSON to provided `io.Writer`, returns success Result
- [x] T016 [US3] Wire `--dry-run` flag in `main.go` — select `DryRunSender` when flag is set

**Checkpoint**: `./loadgen --count 5 --dry-run` prints 5 JSON payloads, no HTTP calls

---

## Phase 5: Polish

- [x] T017 Update `Makefile` — add `loadgen` to build target
- [x] T018 Update `.gitignore` — add `/loadgen`
- [x] T019 Run `go test -race ./...` — all tests pass
- [x] T020 Run full end-to-end: `docker compose up`, `./loadgen --count 50 --rate 25 --workers 2`, verify pets in ClickHouse

---

## Dependencies & Execution Order

- **Phase 1**: No dependencies — start immediately
- **Phase 2**: Tests first (T003-T006), then implementation (T007-T011); T007/T008 are parallel
- **Phase 3**: Depends on Phase 2 completion
- **Phase 4**: Depends on Phase 2 completion (can run parallel with Phase 3)
- **Phase 5**: Depends on all phases complete
