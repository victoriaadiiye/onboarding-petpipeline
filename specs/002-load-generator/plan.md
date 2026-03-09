# Implementation Plan: Load Generator

**Branch**: `002-load-generator` | **Date**: 2026-03-09 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/002-load-generator/spec.md`

## Summary

Build a CLI tool (`loadgen`) that sends randomised pet records to the ingestion endpoint at a configurable rate with multiple concurrent workers, reporting latency percentiles on completion. Follows the existing Go project layout (`cmd/loadgen` + `internal/loadgen`), uses only the standard library plus `golang.org/x/time/rate` (already in go.mod).

## Technical Context

**Language/Version**: Go 1.25
**Primary Dependencies**: `net/http` (std), `flag` (std), `golang.org/x/time/rate` (already in go.mod), `math/rand/v2` (std)
**Storage**: N/A — this is a client-side CLI tool
**Testing**: `go test -race`, table-driven tests, `google/go-cmp`
**Target Platform**: Developer's local machine (macOS/Linux)
**Project Type**: CLI
**Performance Goals**: Sustain configurable rate per worker with <1% overhead
**Constraints**: No new external dependencies beyond what's already in go.mod
**Scale/Scope**: Single binary, ~300-400 lines of production code

## Project Structure

### Source Code (repository root)

```text
cmd/
├── ingest/main.go       # existing
├── consumer/main.go     # existing
└── loadgen/main.go      # NEW — CLI entry point, flag parsing, signal handling

internal/
├── pet/                 # existing — reuse pet.Pet for payload generation
├── ingest/              # existing
├── nats/                # existing
├── clickhouse/          # existing
├── consumer/            # existing
└── loadgen/             # NEW
    ├── generator.go     # random pet generation
    ├── generator_test.go
    ├── runner.go        # orchestrates workers, collects results
    ├── runner_test.go
    ├── sender.go        # HTTP client, rate-limited sending
    ├── sender_test.go
    ├── summary.go       # latency percentile calculation + formatting
    └── summary_test.go
```

**Structure Decision**: Follows existing `cmd/` + `internal/` layout. The `loadgen` package owns generation, sending, orchestration, and reporting. Reuses `internal/pet.Pet` for the data model.

## Key Interfaces

```go
// Sender abstracts the HTTP call for testing.
type Sender interface {
    Send(ctx context.Context, p pet.Pet) Result
}

// Result captures a single request outcome.
type Result struct {
    StatusCode int
    Latency    time.Duration
    Err        error
}
```

## Design Decisions

1. **Rate limiting**: `golang.org/x/time/rate.Limiter` per worker — already proven, already in go.mod.
2. **Result collection**: Each worker sends `Result` values on a shared channel; the main goroutine collects them into a slice for summary computation.
3. **Latency percentiles**: Sort latencies, index at percentile positions. No need for streaming approximation at expected scale.
4. **Graceful shutdown**: `signal.NotifyContext` with `os.Interrupt` — cancels context, workers drain, summary prints.
5. **Random data**: `math/rand/v2` with predefined species/breed/name lists. No `--seed` flag in this iteration but the generator function is deterministic given a `*rand.Rand`.
6. **Dry run**: `Sender` interface allows injecting a no-op sender that prints JSON to stdout.
