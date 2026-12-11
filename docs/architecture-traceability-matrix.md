
# Architecture Traceability Matrix

## 1. Purpose

This matrix connects architectural responsibilities to the services, data ownership, contracts, and verification evidence that must implement them.

It complements the requirements traceability matrix: requirements explain what the platform must do; this matrix explains where the architecture assigns that responsibility.

## 2. Architecture-to-component mapping

| ID | Architectural responsibility | Primary component or domain | Key dependencies | Verification focus |
|---|---|---|---|---|
| ARC-001 | Authenticate identities and evaluate access | Identity service | Identity provider, policy/configuration store | Unauthorized access is rejected |
| ARC-002 | Route and govern external API requests | API gateway | Identity, domain APIs, rate limiting | Authentication, quotas, and error semantics |
| ARC-003 | Maintain drone and fleet records | Fleet service | PostgreSQL/PostGIS where applicable, event publisher | Lifecycle integrity and ownership |
| ARC-004 | Validate pilot eligibility and assignment | Pilot service | Identity, fleet, mission | Eligibility and authorization checks |
| ARC-005 | Maintain airspace geometry and restrictions | Airspace service | PostgreSQL/PostGIS, external restriction feeds | Spatial and temporal correctness |
| ARC-006 | Allocate slots and manage reservations | Airspace/reservation domain | Airspace, mission, concurrency controls | Conflicting allocations are prevented |
| ARC-007 | Manage listings and commercial reservation state | Marketplace service | Airspace, payment provider, audit | Idempotency and reconciliation |
| ARC-008 | Coordinate mission lifecycle | Mission orchestrator | Fleet, pilot, airspace, planning, safety | State-machine and ownership invariants |
| ARC-009 | Generate and version candidate routes | Planning engine | Airspace, weather, drone capability, constraints | Route validity and bounded computation |
| ARC-010 | Detect and resolve candidate conflicts | Conflict engine | Route plans, reservations, spatial-temporal state | Conflict scenario correctness |
| ARC-011 | Evaluate mandatory execution constraints | Safety engine | Authoritative policy and validated state | Fail-closed behavior for required checks |
| ARC-012 | Authorize and deliver commands | Command service | Identity, safety, signing keys, drone connectivity | Expiry, ordering, signature, replay protection |
| ARC-013 | Receive and validate telemetry | Telemetry gateway | Drone connections, schema definitions | Input validation and overload behavior |
| ARC-014 | Process and route telemetry events | Telemetry processor | Kafka, schemas, storage sinks | Duplicate handling and replay |
| ARC-015 | Publish durable domain events | Event-producing services | Transactional outbox or equivalent reliable publication | No silent loss between state commit and publication |
| ARC-016 | Store authoritative transactional state | PostgreSQL ownership domains | Migration and backup systems | Transaction integrity and recovery |
| ARC-017 | Maintain ephemeral low-latency state | Redis-backed components | Authoritative source and reconstruction path | Cache loss and stale state handling |
| ARC-018 | Store historical telemetry and artifacts | S3-backed storage | Telemetry pipelines, access policies | Durability, access, and retention |
| ARC-019 | Provide search and analytical projections | OpenSearch-backed projections | Kafka or batch indexing pipelines | Projection lag and rebuild behavior |
| ARC-020 | Provide cross-service observability | Telemetry and observability stack | OpenTelemetry instrumentation | Correlation and signal completeness |
| ARC-021 | Operate regional cells independently | Regional deployment architecture | Regional data stores and service deployments | Fault isolation and bounded dependencies |
| ARC-022 | Transfer mission ownership safely | Mission orchestration and regional coordination | Leases, fencing tokens, authoritative state | Stale-owner prevention |
| ARC-023 | Support human takeover and emergency preemption | Command and operating-mode path | Identity, safety, command sequencing | Priority and race-condition correctness |
| ARC-024 | Evaluate AI proposals under policy | Autonomy policy and planning components | Model serving, policy engine, safety engine | AI cannot bypass mandatory gates |
| ARC-025 | Recover from regional or service failure | Reliability and disaster recovery | Backups, event replay, ownership reconciliation | Measured recovery and no split-brain authority |

## 3. Contract traceability

Each component must identify its externally visible contracts:
- REST/OpenAPI interfaces.
- gRPC/Protobuf interfaces, where used.
- Published and consumed event schemas.
- Database ownership and migration responsibility.
- Configuration and secret dependencies.
- SLOs and failure behavior.
- Required authorization and audit events.

Contracts must identify compatibility expectations and the responsible owner.

## 4. Data ownership rule

Every authoritative entity must have one documented write authority within its ownership boundary. Read replicas and derived projections may serve reads but must not silently accept authoritative writes.

Cross-region operations require explicit ownership transfer or a domain-specific consistency protocol. No generic global transaction is assumed.

## 5. Verification mapping

Architecture claims should be verified using the appropriate method:

- **Static review:** boundaries, dependency direction, and policy constraints.
- **Contract tests:** API and event compatibility.
- **Integration tests:** persistence and cross-service behavior.
- **Fault injection:** retries, outages, stale ownership, and recovery.
- **Simulation:** route, conflict, autonomy, and emergency scenarios.
- **Performance tests:** capacity, latency, throughput, and overload behavior.
- **Operational exercises:** runbooks, alerts, failover, and restore.

## 6. Change management

A new service or material responsibility change requires updates to this matrix, the service catalog, dependency map, relevant contracts, and applicable diagrams. Ownership must be resolved before the component is considered ready for independent deployment.
