# Feature Specification: Pet Pipeline

**Feature Branch**: `001-pet-pipeline`
**Created**: 2026-03-09
**Status**: Draft
**Input**: User description: "Build a small data ingestion pipeline for pet records with HTTP ingestion, NATS JetStream messaging, ClickHouse persistence, and a query API."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Ingest a Pet Record (Priority: P1)

A developer sends pet data to the ingestion endpoint. The system validates the payload, assigns a unique identifier, publishes the record to a message queue, and persists it in a data store. The developer receives confirmation with the assigned ID.

**Why this priority**: This is the core write path — without ingestion, there is no data in the pipeline and nothing else works.

**Independent Test**: Can be fully tested by POSTing a JSON pet record to the ingestion endpoint and confirming a 201 response with an ID field. The record should appear in the data store within a few seconds.

**Acceptance Scenarios**:

1. **Given** the full stack is running, **When** a valid pet JSON payload is POSTed to `/ingest`, **Then** the system returns 201 Created with a JSON body containing a UUID `id` field.
2. **Given** the full stack is running, **When** a pet is ingested, **Then** the record is persisted in the data store and can be retrieved within a few seconds.
3. **Given** the ingestion endpoint is running, **When** an empty body or payload missing `name` or `species` is POSTed, **Then** the system returns 400 Bad Request.
4. **Given** the ingestion endpoint is running, **When** the message queue is unavailable, **Then** the system returns 500 Internal Server Error.

---

### User Story 2 - Query All Pets (Priority: P2)

A developer queries the system for all ingested pet records. The system returns a paginated list of pets ordered by most recently ingested first.

**Why this priority**: The read path completes the round-trip — without it, there is no way to verify data made it through the pipeline.

**Independent Test**: Can be tested by ingesting several pets, then calling the list endpoint and verifying the returned array matches what was ingested.

**Acceptance Scenarios**:

1. **Given** multiple pets have been ingested, **When** `GET /pets` is called, **Then** a JSON array of all pets is returned, ordered by ingestion time descending.
2. **Given** multiple pets have been ingested, **When** `GET /pets?limit=2` is called, **Then** exactly 2 records are returned.
3. **Given** no pets have been ingested, **When** `GET /pets` is called, **Then** an empty JSON array is returned.

---

### User Story 3 - Query a Single Pet by ID (Priority: P2)

A developer retrieves a specific pet record by its unique identifier.

**Why this priority**: Same priority as listing — both are needed to verify round-trip data integrity.

**Independent Test**: Can be tested by ingesting a pet, capturing the returned ID, and calling the detail endpoint with that ID.

**Acceptance Scenarios**:

1. **Given** a pet with a known UUID exists, **When** `GET /pets/{id}` is called, **Then** the correct pet record is returned as JSON.
2. **Given** a non-existent UUID is provided, **When** `GET /pets/{id}` is called, **Then** the system returns 404 Not Found.

---

### User Story 4 - Filter Pets by Species (Priority: P3)

A developer queries for pets of a specific species. The list endpoint accepts an optional species filter.

**Why this priority**: This is an enhancement on top of the basic list functionality. The pipeline works without it.

**Independent Test**: Can be tested by ingesting pets of different species (cat, dog, hamster) and querying with the species filter to verify only matching records are returned.

**Acceptance Scenarios**:

1. **Given** pets of species cat, dog, and hamster have been ingested, **When** `GET /pets?species=cat` is called, **Then** only cat records are returned.
2. **Given** pets exist, **When** `GET /pets` is called without a species filter, **Then** all pets are returned regardless of species.
3. **Given** no pets of species "parrot" exist, **When** `GET /pets?species=parrot` is called, **Then** an empty JSON array is returned.

---

### User Story 5 - Full Stack Cold Start (Priority: P1)

A new team member clones the repository and starts the entire system with a single command. They can immediately ingest a pet and query it back without any additional setup.

**Why this priority**: If the system cannot be started easily, nothing else can be validated. This is fundamental to the onboarding experience.

**Independent Test**: Can be tested by tearing down all containers, starting fresh, POSTing a pet, waiting a moment, and GETting it back.

**Acceptance Scenarios**:

1. **Given** the repository is freshly cloned, **When** the container orchestration command is run, **Then** all services start without errors.
2. **Given** all services are running from a cold start, **When** a pet is POSTed and then queried, **Then** the record round-trips through the queue into the data store and is returned by the query endpoint.

---

### Edge Cases

- What happens when a pet record has valid `name` and `species` but missing optional fields (`breed`, `age`, `weight_kg`)? The system should accept the record with zero/empty defaults.
- What happens when the consumer is stopped and pets are ingested? Messages should queue in the message broker and be consumed when the consumer restarts (durable consumer guarantee).
- What happens when a duplicate pet (same data, different request) is ingested? Each ingestion should produce a new record with a unique ID.
- What happens when the data store is temporarily unavailable during consumption? The consumer should log the failure, nack the message, and retry.
- What happens when the `limit` query parameter is zero or negative? The system should fall back to the default limit (50).
- What happens when `species` filter value contains special characters or SQL-like input? The system must use parameterised queries — no string interpolation.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST accept pet records via an HTTP POST endpoint at `/ingest`.
- **FR-002**: System MUST validate that `name` and `species` fields are present and non-empty in every ingested record.
- **FR-003**: System MUST assign a UUID to each ingested record before publishing.
- **FR-004**: System MUST return 201 Created with the full pet record (including assigned ID) on successful ingestion.
- **FR-005**: System MUST return 400 Bad Request for invalid or incomplete payloads.
- **FR-006**: System MUST publish each validated pet record to a message queue for asynchronous processing.
- **FR-007**: System MUST consume messages from the queue and persist them in a columnar data store.
- **FR-008**: System MUST use a durable consumer so messages are not lost if the consumer restarts.
- **FR-009**: System MUST expose `GET /pets` returning all records ordered by ingestion time descending, with a configurable `limit` parameter (default 50).
- **FR-010**: System MUST expose `GET /pets/{id}` returning a single record by UUID, or 404 if not found.
- **FR-011**: System MUST support filtering by `species` on the list endpoint via a query parameter.
- **FR-012**: System MUST use parameterised queries for all data store access — no string interpolation.
- **FR-013**: System MUST return 500 Internal Server Error if publishing to the message queue fails.
- **FR-014**: Consumer MUST log insert failures and nack/retry failed messages.
- **FR-015**: The entire stack MUST be startable with a single container orchestration command from a cold start.

### Key Entities

- **Pet**: A pet record with a unique identifier, name, species, breed, age, weight, and ingestion timestamp. Species is a low-cardinality dimension (cat, dog, hamster, etc.).
- **Message**: A serialised pet record published to a message stream after ingestion, consumed exactly once by the persistence consumer.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A pet record can be ingested and queried back within 5 seconds of submission on a cold-started stack.
- **SC-002**: The system correctly rejects 100% of payloads missing required fields with a 400 response.
- **SC-003**: All ingested records are persisted — zero message loss when the consumer is running.
- **SC-004**: After consumer restart, all messages queued during downtime are consumed and persisted (at-least-once delivery).
- **SC-005**: Species filtering returns only matching records with no false positives or false negatives.
- **SC-006**: A new team member can clone the repository and have the full system running with a single command, no additional setup required.
- **SC-007**: The list endpoint respects the `limit` parameter, returning exactly the requested number of records (or fewer if insufficient data exists).

## Assumptions

- The system does not require authentication or authorisation — it is an internal development/onboarding tool.
- All services run locally via container orchestration; no cloud deployment is in scope.
- The pet data model is fixed and does not need to support schema evolution in this iteration.
- A single consumer instance is sufficient; horizontal scaling is out of scope but noted as a future enhancement.
- The default list limit of 50 records is adequate for the expected data volume.
- Optional pet fields (`breed`, `age`, `weight_kg`) default to zero values when not provided.
