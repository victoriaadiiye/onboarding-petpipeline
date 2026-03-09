# Phase 1 Data Model: Pet Pipeline

**Feature**: 001-pet-pipeline
**Date**: 2026-03-09
**Status**: Complete

## Entities

### Pet

The Pet entity represents a single pet record ingested into the pipeline. It is the only domain entity in this system.

#### Go Struct Definition

```go
package pet

import "time"

// Pet represents a pet record in the pipeline.
type Pet struct {
    ID         string    `json:"id"`
    Name       string    `json:"name"`
    Species    string    `json:"species"`
    Breed      string    `json:"breed"`
    Age        uint8     `json:"age"`
    WeightKg   float32   `json:"weight_kg"`
    IngestedAt time.Time `json:"ingested_at"`
}
```

#### Field Definitions

| Field | Go Type | JSON Key | ClickHouse Type | Required | Default | Description |
|-------|---------|----------|----------------|----------|---------|-------------|
| ID | `string` | `id` | `UUID` | System-assigned | `generateUUIDv4()` | Unique identifier (UUID v4), assigned by ingestion service |
| Name | `string` | `name` | `String` | Yes | (none) | Pet's name, must be non-empty |
| Species | `string` | `species` | `LowCardinality(String)` | Yes | (none) | Pet's species (e.g., cat, dog, hamster), must be non-empty |
| Breed | `string` | `breed` | `String` | No | `""` | Pet's breed, empty string if not provided |
| Age | `uint8` | `age` | `UInt8` | No | `0` | Pet's age in years, zero if not provided |
| WeightKg | `float32` | `weight_kg` | `Float32` | No | `0.0` | Pet's weight in kilograms, zero if not provided |
| IngestedAt | `time.Time` | `ingested_at` | `DateTime` | System-assigned | `now()` | Timestamp of when the record was persisted |

#### Validation Rules

The `Validate()` method on the Pet struct enforces these rules at ingestion time:

| Rule | Field(s) | Condition | Error Message |
|------|----------|-----------|---------------|
| V-001 | `name` | Must be non-empty after trimming whitespace | `"name is required"` |
| V-002 | `species` | Must be non-empty after trimming whitespace | `"species is required"` |
| V-003 | `age` | Must be in range 0-255 (uint8 natural constraint) | Enforced by type system |
| V-004 | `weight_kg` | Must be non-negative | `"weight_kg must not be negative"` |

**Note**: There is no validation against a fixed species list. The `LowCardinality` ClickHouse type optimises storage for repeated string values without restricting the domain. This is intentional per the spec's assumption that "the pet data model is fixed and does not need to support schema evolution."

#### Validation Implementation

```go
package pet

import (
    "errors"
    "strings"
)

// Validate checks that required fields are present and values are within range.
// It returns an error describing all validation failures.
func (p Pet) Validate() error {
    var errs []string
    if strings.TrimSpace(p.Name) == "" {
        errs = append(errs, "name is required")
    }
    if strings.TrimSpace(p.Species) == "" {
        errs = append(errs, "species is required")
    }
    if p.WeightKg < 0 {
        errs = append(errs, "weight_kg must not be negative")
    }
    if len(errs) > 0 {
        return errors.New(strings.Join(errs, "; "))
    }
    return nil
}
```

## ClickHouse Schema

### Table: `pets`

```sql
CREATE TABLE IF NOT EXISTS pets (
    id          UUID DEFAULT generateUUIDv4(),
    name        String,
    species     LowCardinality(String),
    breed       String,
    age         UInt8,
    weight_kg   Float32,
    ingested_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY (species, ingested_at);
```

#### Schema Design Decisions

| Decision | Rationale |
|----------|-----------|
| `MergeTree` engine | Standard ClickHouse engine for analytics workloads. Supports efficient range queries and ordering. |
| `ORDER BY (species, ingested_at)` | Primary sort key optimises the two most common query patterns: filtering by species and ordering by ingestion time. |
| `LowCardinality(String)` for species | Species values repeat frequently (cat, dog, hamster, etc.). LowCardinality uses dictionary encoding, reducing storage and improving query performance for low-cardinality columns. |
| `UUID DEFAULT generateUUIDv4()` | ClickHouse-level default as a safety net. In practice, the UUID is always assigned by the Go ingestion service before persistence. |
| `DateTime DEFAULT now()` | Captures when the record was inserted into ClickHouse. The consumer sets this explicitly when inserting so the timestamp reflects persistence time, not message publish time. |
| No primary key beyond ORDER BY | In MergeTree, `ORDER BY` defines the primary index. No separate `PRIMARY KEY` clause is needed since we want the sort order and index to match. |
| No `TTL` clause | Data retention is not in scope. Records are kept indefinitely per the spec assumptions. |

## Message Format (NATS)

Pet records are serialised as JSON when published to and consumed from NATS JetStream.

**Subject**: `pets.ingested`
**Stream**: `PETS`

### Message Payload

The NATS message body is the full Pet struct serialised as JSON, including the system-assigned `id` but excluding `ingested_at` (which is set at persistence time).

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

The `ingested_at` field is omitted from the message because it represents the ClickHouse insertion timestamp, not the publish timestamp. The consumer sets it when inserting.

## Query Patterns

### List Pets

```sql
SELECT id, name, species, breed, age, weight_kg, ingested_at
FROM pets
WHERE species = {species:String}  -- optional, omitted when no filter
ORDER BY ingested_at DESC
LIMIT {limit:UInt32}
```

- Default limit: 50 (FR-009)
- When `limit` is zero or negative, fallback to 50 (edge case from spec)
- When `species` is empty, the WHERE clause is omitted to return all species

### Get Pet by ID

```sql
SELECT id, name, species, breed, age, weight_kg, ingested_at
FROM pets
WHERE id = {id:UUID}
LIMIT 1
```

- Returns the single matching row or empty result (mapped to 404)

### Insert Pet

```sql
INSERT INTO pets (id, name, species, breed, age, weight_kg, ingested_at)
VALUES ({id:UUID}, {name:String}, {species:String}, {breed:String}, {age:UInt8}, {weight_kg:Float32}, now())
```

- All values are parameterised (FR-012)
- `ingested_at` is set to `now()` at insert time

## Response Formats

### Ingestion Response (201 Created)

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

Note: `ingested_at` is not included in the ingestion response because the record has not yet been persisted to ClickHouse (it is queued in NATS).

### Query Response - List (200 OK)

```json
[
  {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "name": "Biscuit",
    "species": "cat",
    "breed": "tabby",
    "age": 4,
    "weight_kg": 5.2,
    "ingested_at": "2026-03-09T14:30:00Z"
  }
]
```

An empty result returns `[]` (empty JSON array), never `null`.

### Query Response - Single Pet (200 OK)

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

### Error Response (400 / 404 / 500)

```json
{
  "error": "descriptive error message"
}
```
