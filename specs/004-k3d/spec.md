# Feature Specification: k3d Kubernetes Deployment

**Feature Branch**: `004-k3d`
**Created**: 2026-03-09
**Status**: Draft
**Input**: User description: "Deploy pet pipeline into local k3d Kubernetes cluster"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - One-Command k3d Deployment (Priority: P1)

A developer creates a local k3d cluster and deploys the entire pet pipeline (NATS, ClickHouse, ingest, consumer) with a single Makefile target. They can then ingest and query pets via the exposed ports.

**Why this priority**: This is the entire purpose of the feature — if the cluster doesn't come up, nothing works.

**Independent Test**: Run `make k3d-up`, wait for all pods to be ready, POST a pet, GET it back.

**Acceptance Scenarios**:

1. **Given** k3d and kubectl are installed, **When** `make k3d-up` is run, **Then** a k3d cluster is created and all pods reach Running/Ready state within 90 seconds.
2. **Given** the cluster is running, **When** a pet is POSTed to the exposed ingest port, **Then** it returns 201 and the pet is queryable via `GET /pets`.
3. **Given** the cluster is running, **When** `make k3d-down` is run, **Then** the cluster is destroyed cleanly.

---

### User Story 2 - Kubernetes Manifests (Priority: P1)

All services are defined as Kubernetes Deployments and Services with proper health checks, resource limits, and configuration via environment variables.

**Why this priority**: Without manifests, there is nothing to deploy. Co-equal with US1.

**Independent Test**: `kubectl apply -f k8s/` succeeds and all resources are created.

**Acceptance Scenarios**:

1. **Given** the manifests exist, **When** applied to any k3d cluster, **Then** NATS, ClickHouse, ingest, and consumer Deployments are created with correct image references.
2. **Given** manifests are applied, **When** pods start, **Then** readiness/liveness probes pass and pods become Ready.
3. **Given** the ingest Service exists, **When** traffic is sent to its ClusterIP port, **Then** it routes to the ingest pod on port 8080.

---

### Edge Cases

- What if the k3d cluster already exists? `make k3d-up` should detect it and skip creation.
- What if the Docker images aren't loaded into k3d? Images must be imported into the cluster after build.
- What if ClickHouse or NATS isn't ready when ingest/consumer start? Use init containers or readiness dependencies.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST provide Kubernetes manifests in a `k8s/` directory for all four services.
- **FR-002**: Each service MUST have a Deployment and a Service manifest.
- **FR-003**: NATS and ClickHouse MUST use official Docker images (same versions as docker-compose.yml).
- **FR-004**: Ingest and consumer MUST use locally-built images imported into k3d.
- **FR-005**: System MUST provide `make k3d-up` and `make k3d-down` targets.
- **FR-006**: `make k3d-up` MUST: create cluster, build images, import images, apply manifests, wait for pods ready.
- **FR-007**: The ingest service MUST be accessible from the host via k3d port mapping.
- **FR-008**: ClickHouse init.sql MUST be applied via a ConfigMap mounted as init script.
- **FR-009**: All pods MUST have readiness probes.
- **FR-010**: NATS and ClickHouse MUST start before ingest and consumer (via init containers that wait for readiness).

### Key Entities

- **k3d cluster**: Named `pet-pipeline`, with port mapping for ingest service.
- **Kubernetes manifests**: Deployments, Services, ConfigMap for init.sql.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: From a clean state, `make k3d-up` creates a working cluster in under 3 minutes.
- **SC-002**: All pods reach Ready state. `kubectl get pods` shows 4 pods Running.
- **SC-003**: `curl http://localhost:<mapped-port>/ingest` with a pet payload returns 201.
- **SC-004**: `make k3d-down` destroys the cluster in under 30 seconds.
