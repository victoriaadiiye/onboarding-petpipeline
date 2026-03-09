# Implementation Plan: Multi-Stream Species Routing

**Branch**: `003-multi-stream` | **Date**: 2026-03-09 | **Spec**: [spec.md](./spec.md)

## Summary

Refactor the pipeline to route pet records by species through NATS subject-based routing (`pets.<species>`) and persist into per-species ClickHouse tables. The `PETS` stream uses `pets.*` wildcard. One durable consumer per species. A ClickHouse `Merge` engine table provides unified cross-species queries.

## Technical Context

**Language/Version**: Go 1.25
**Primary Dependencies**: Same as 001 — no new dependencies
**Storage**: ClickHouse per-species tables + Merge table
**Testing**: `go test -race`, table-driven tests
**Changes**: Refactor existing publisher, consumer, repository, and init.sql. No new packages.

## Key Design Decisions

1. **Single stream, multiple consumers**: One `PETS` stream with `pets.*` wildcard. Per-species durable consumers use `FilterSubject` to receive only their species. This is simpler than N separate streams.

2. **Known species list**: Defined in `internal/pet/species.go` — `cat`, `dog`, `hamster`, `rabbit`, `parrot`, plus `other` as catch-all.

3. **ClickHouse Merge table**: `pets_all` uses `Merge(currentDatabase(), '^pets_')` engine to span all species tables. The query repository reads from `pets_all` for unfiltered queries and `pets_<species>` for filtered queries.

4. **Backward compatibility**: The `pets` table is dropped/renamed and replaced by `pets_all`. The query API behaviour is unchanged externally.

## Files Changed

```text
internal/pet/species.go          # NEW — known species list + NormalizeSpecies()
internal/pet/species_test.go     # NEW — tests
internal/nats/publisher.go       # MODIFIED — publish to pets.<species>
internal/nats/publisher_test.go  # MODIFIED — verify subject routing
internal/clickhouse/repository.go      # MODIFIED — per-species table inserts, Merge table reads
internal/clickhouse/repository_test.go # MODIFIED — integration tests
internal/consumer/consumer.go    # MODIFIED — multi-species consumer loop
internal/consumer/consumer_test.go # MODIFIED — tests
cmd/consumer/main.go             # MODIFIED — create per-species durable consumers
cmd/ingest/main.go               # MODIFIED — ensure stream with pets.* subjects
init.sql                         # MODIFIED — per-species tables + Merge table
```
