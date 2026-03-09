# Feature Specification: Load Generator

**Feature Branch**: `002-load-generator`
**Created**: 2026-03-09
**Status**: Draft
**Input**: User description: "Configurable load generator for pet pipeline stress testing"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Generate Load at a Fixed Rate (Priority: P1)

A developer runs the load generator CLI to send a configurable number of randomised pet records to the ingestion endpoint at a steady rate, validating that the pipeline handles sustained throughput without errors.

**Why this priority**: The core purpose of the tool — without rate-controlled load generation, there is no stress testing capability.

**Independent Test**: Can be fully tested by running the generator against a live stack, verifying that the correct number of requests were sent and the reported success/failure counts match server-side data.

**Acceptance Scenarios**:

1. **Given** the pet pipeline is running, **When** the user runs `./loadgen --count 100 --rate 10 --url http://localhost:8180/ingest`, **Then** 100 pet records are sent at approximately 10 requests/second and a summary is printed showing total sent, successes, failures, and p50/p95/p99 latencies.
2. **Given** the pet pipeline is running, **When** `--count 0` is provided, **Then** the generator runs indefinitely until interrupted with Ctrl+C, printing a final summary on shutdown.
3. **Given** the load generator is running, **When** the user sends SIGINT, **Then** in-flight requests complete, no new requests are started, and the summary is printed.

---

### User Story 2 - Parallel Workers (Priority: P2)

A developer runs the load generator with multiple concurrent workers to test the pipeline under parallel load, simulating multiple clients.

**Why this priority**: Concurrency amplifies throughput and exposes race conditions — essential for meaningful stress testing, but the tool is still useful with a single worker.

**Independent Test**: Can be tested by running with `--workers 5` and verifying that the effective throughput is approximately `rate * workers` and all workers contribute to the summary.

**Acceptance Scenarios**:

1. **Given** the pipeline is running, **When** `./loadgen --count 200 --rate 10 --workers 4 --url http://localhost:8180/ingest` is run, **Then** 200 total records are sent across 4 workers (50 each) at approximately 40 total requests/second.
2. **Given** multiple workers are running, **When** the summary is printed, **Then** the latency percentiles reflect the aggregate across all workers.

---

### User Story 3 - Dry Run Mode (Priority: P3)

A developer validates the generated pet payloads and CLI configuration without actually sending HTTP requests, useful for debugging and pipeline-independent testing.

**Why this priority**: A nice-to-have for development and debugging — the tool functions without it.

**Independent Test**: Can be tested by running with `--dry-run` and verifying that no HTTP requests are made but the generated payloads are printed to stdout.

**Acceptance Scenarios**:

1. **Given** no pipeline is running, **When** `./loadgen --count 5 --dry-run` is run, **Then** 5 generated pet JSON payloads are printed to stdout and the process exits successfully.
2. **Given** `--dry-run` is specified, **When** combined with `--rate` and `--workers`, **Then** the rate limiting and worker distribution are still applied (to validate timing behaviour).

---

### Edge Cases

- What happens when `--rate` is 0 or negative? The system should reject the input with a clear usage error.
- What happens when `--url` points to an unreachable host? Requests should fail and be counted in the failure total, not panic.
- What happens when `--workers` exceeds `--count`? Each worker should get at least 0 records, and the total should still equal `--count`.
- What happens when the server returns non-201 responses? They should be counted as failures in the summary.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST provide a CLI binary (`loadgen`) that sends randomised pet records to a configurable HTTP endpoint.
- **FR-002**: System MUST accept `--count` (number of records to send; 0 = infinite), `--rate` (requests per second per worker; default 10), `--workers` (concurrent workers; default 1), and `--url` (target endpoint; default `http://localhost:8180/ingest`) flags.
- **FR-003**: System MUST generate randomised but valid pet records (random name, species from a predefined list, random breed/age/weight within reasonable ranges).
- **FR-004**: System MUST rate-limit each worker independently using a token-bucket or time.Ticker approach.
- **FR-005**: System MUST distribute `--count` records evenly across workers (remainder goes to the first workers).
- **FR-006**: System MUST print a summary on completion or interruption containing: total sent, successes, failures, elapsed time, and p50/p95/p99 latency percentiles.
- **FR-007**: System MUST handle SIGINT/SIGTERM gracefully — stop sending new requests, wait for in-flight requests, then print the summary.
- **FR-008**: System MUST support `--dry-run` mode that prints generated payloads to stdout without making HTTP requests.

### Key Entities

- **LoadConfig**: CLI configuration containing count, rate, workers, URL, and dry-run flag.
- **Result**: Per-request outcome containing status code, latency duration, and any error.
- **Summary**: Aggregate statistics computed from all results.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Running `./loadgen --count 100 --rate 50 --workers 2` completes within 2 seconds (±10%) against a running pipeline and reports accurate counts.
- **SC-002**: The latency percentiles reported by the generator are within 5ms of actual observed latencies (no systematic measurement error).
- **SC-003**: After `--count N` records are sent, `GET /pets?limit=N` returns exactly N records in the data store (given sufficient consumer processing time).
- **SC-004**: Ctrl+C during an infinite run (`--count 0`) produces a clean summary within 2 seconds.

## Assumptions

- The load generator targets the existing pet pipeline `/ingest` endpoint — no changes to the pipeline are needed.
- The generator runs outside of Docker, directly on the developer's machine.
- Randomised data does not need to be deterministic/seedable in this iteration (but the design should not preclude adding a `--seed` flag later).
- Latency measurement covers the full HTTP round-trip (request sent to response received).
