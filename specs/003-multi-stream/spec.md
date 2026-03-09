# Feature Specification: Multi-Stream Species Routing

**Feature Branch**: `003-multi-stream`
**Created**: 2026-03-09
**Status**: Draft
**Input**: User description: "Multiple NATS streams, consumers, and ClickHouse tables — one per animal species"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Species-Routed Publishing (Priority: P1)

A developer ingests a pet record and the system routes it to a species-specific NATS subject (`pets.cat`, `pets.dog`, etc.) instead of the generic `pets.ingested` subject. The single `PETS` stream captures all species subjects via wildcard.

**Why this priority**: Publishing is the write-path entry point — nothing downstream works without correct subject routing.

**Independent Test**: Ingest a cat and a dog, verify each message lands on the correct NATS subject.

**Acceptance Scenarios**:

1. **Given** the stack is running, **When** a pet with species "cat" is ingested, **Then** the message is published to subject `pets.cat`.
2. **Given** the stack is running, **When** a pet with species "dog" is ingested, **Then** the message is published to subject `pets.dog`.
3. **Given** the stream is configured, **Then** the `PETS` stream subscribes to `pets.*` and captures all species.

---

### User Story 2 - Per-Species Consumer & Table (Priority: P1)

The consumer process spawns one durable consumer per known species. Each consumer reads from its species subject and writes to a species-specific ClickHouse table (`pets_cat`, `pets_dog`, etc.).

**Why this priority**: This is the core of the feature — separate consumption and storage per species.

**Independent Test**: Ingest pets of different species, verify each appears only in its species-specific table.

**Acceptance Scenarios**:

1. **Given** the stack is running, **When** a cat pet is ingested, **Then** it appears in the `pets_cat` table and NOT in `pets_dog`.
2. **Given** the consumer is running, **When** a dog pet is ingested, **Then** the `pets-dog` durable consumer processes it into `pets_dog`.
3. **Given** the consumer restarts, **When** it resumes, **Then** each species consumer picks up from its last acknowledged position.

---

### User Story 3 - Unified Query API (Priority: P2)

The query API (`GET /pets`, `GET /pets/{id}`) continues to work across all species. When a species filter is provided, the query targets only that species table. Without a filter, it queries all tables.

**Why this priority**: The API must remain backward-compatible, but the feature is usable even with direct table access.

**Independent Test**: Ingest cats and dogs, query with and without species filter, verify correct results.

**Acceptance Scenarios**:

1. **Given** pets exist in `pets_cat` and `pets_dog`, **When** `GET /pets` is called, **Then** results from all species are returned.
2. **Given** pets exist in `pets_cat`, **When** `GET /pets?species=cat` is called, **Then** only `pets_cat` records are returned.
3. **Given** a pet with known ID exists in `pets_dog`, **When** `GET /pets/{id}` is called, **Then** the correct record is returned.

---

### Edge Cases

- What happens when a pet has an unknown species (not in the predefined list)? It should be routed to a catch-all `pets.other` subject and `pets_other` table.
- What happens when a species table does not exist at startup? The init SQL must create all known species tables.
- What happens when the consumer receives a message for a species it doesn't have a consumer for? This shouldn't happen with wildcard subject filtering, but the catch-all handles it.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Publisher MUST route messages to `pets.<species>` subjects based on the pet's species field.
- **FR-002**: The `PETS` stream MUST subscribe to `pets.*` to capture all species subjects.
- **FR-003**: System MUST create one durable consumer per known species, each filtering on `pets.<species>`.
- **FR-004**: System MUST create per-species ClickHouse tables: `pets_cat`, `pets_dog`, `pets_hamster`, `pets_rabbit`, `pets_parrot`, `pets_other`.
- **FR-005**: Each species consumer MUST write exclusively to its corresponding table.
- **FR-006**: The query API MUST query the correct species table when a species filter is provided.
- **FR-007**: The query API MUST query across all species tables when no species filter is provided (using a Merge table or UNION query).
- **FR-008**: `GET /pets/{id}` MUST search across all tables to find the record.
- **FR-009**: Unknown species MUST be routed to `pets.other` and stored in `pets_other`.
- **FR-010**: The old `pets` table MUST be replaced by a `pets_all` Merge table that spans all species tables.

### Key Entities

- **Species**: A predefined set: cat, dog, hamster, rabbit, parrot. Anything else maps to "other".
- **Per-species table**: Same schema as the original `pets` table but partitioned by species.
- **Merge table**: `pets_all` — a ClickHouse Merge engine table that reads from all `pets_*` tables.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After ingesting 10 cats and 10 dogs, `pets_cat` contains exactly 10 records and `pets_dog` contains exactly 10 records.
- **SC-002**: `GET /pets` returns all 20 records. `GET /pets?species=cat` returns exactly 10.
- **SC-003**: Consumer restart causes no message loss — each species consumer resumes from its durable position.
- **SC-004**: An unknown species "snake" routes to `pets_other` table.
