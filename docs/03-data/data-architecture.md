# Data Architecture

## 1. Purpose

This document defines the data architecture for the Drone Fleet Coordination & Airspace Marketplace. It establishes authoritative data ownership, storage responsibilities, regional boundaries, access patterns, retention policies, and recovery principles.

The platform coordinates physical drones and missions across regional airspace. Data design must therefore account for more than conventional application CRUD operations: stale state, duplicate telemetry, network partitions, delayed commands, and incorrect recovery assumptions can affect physical operations.

## 2. Architecture Principles

1. **One authoritative owner per business entity.** Services own their domain records and expose changes through APIs and events.
2. **Regional ownership by default.** Operational data is assigned to a region and a regional cell; global services maintain only the cross-region data required for their responsibilities.
3. **PostgreSQL is the transactional system of record.** Redis, Kafka, S3, and OpenSearch do not replace authoritative transactional records.
4. **Derived state is rebuildable.** Caches, search indexes, analytical aggregates, and projections can be reconstructed from authoritative records and durable events where retention permits.
5. **Physical state is not inferred from a database write alone.** A command being accepted or published does not prove that a drone received or executed it.
6. **Data locality is a safety and compliance boundary.** Cross-region access must follow explicit policy and authorization.
7. **Every state transition is auditable.** Mission decisions, command authorization, safety decisions, takeover, and reconciliation outcomes must retain traceable identifiers.
8. **Retention is purpose-specific.** Operational records, high-volume telemetry, audit evidence, and analytical aggregates have different retention requirements.
9. **Data contracts are versioned.** Producers and consumers must support controlled schema evolution.
10. **Recovery is reconciliation, not blind replay.** Historical events may be replayed for reconstruction, but replay must not automatically reissue physical commands.

## 3. Storage Responsibilities

| Store | Primary responsibility | Authoritative for |
|---|---|---|
| PostgreSQL/PostGIS | Transactional control-plane records and spatial queries | Domain records explicitly owned by a service |
| Redis | Low-latency ephemeral state and coordination hints | No durable business entity by default |
| Kafka | Durable event transport within configured retention | Event log during its retention window, not overall business truth |
| Amazon S3 | Historical objects, telemetry archives, replay inputs, exports | Immutable archived objects and their object metadata |
| OpenSearch | Search, operational exploration, and analytics projections | No transactional business entity |
| Local in-memory state | Short-lived computation and buffering | Nothing requiring durability |

## 4. Domain Ownership

| Domain | Owning service | Primary persistence |
|---|---|---|
| Identity and access | Identity service | PostgreSQL |
| Fleet and drone registration | Fleet service | PostgreSQL/PostGIS |
| Pilot sessions and control assignments | Pilot service | PostgreSQL plus ephemeral session state |
| Airspace and restrictions | Airspace service | PostgreSQL/PostGIS |
| Marketplace listings and reservations | Marketplace service | PostgreSQL |
| Mission lifecycle | Mission orchestrator | PostgreSQL |
| Command authorization and audit | Safety/command authority boundary | PostgreSQL audit records and durable event trail |
| Telemetry ingestion | Telemetry gateway/processor | Kafka, then durable sinks |
| Current drone/fleet hot state | Telemetry processor and state projection | Redis projection, with durable source records as configured |
| Historical flight data | Telemetry/storage pipeline | S3, with catalog/index metadata |
| Search and analytics | Analytics projection services | OpenSearch |

Service names are logical ownership boundaries; deployment may consolidate services initially, but ownership must remain explicit.

## 5. Regional Data Boundaries

Each regional cell owns its operational mission state, command sequence state, regional telemetry processing, and regional coordination records for the entities assigned to it. The global control plane handles cross-region identity, configuration, fleet discovery, policy distribution, and global reporting where permitted.

A global directory may identify an entity's owning region. It must not become a second writer for regional mission state.

Cross-region transfer is an explicit workflow:

1. Validate transfer eligibility and regional policy.
2. Establish the destination's readiness.
3. Freeze or fence the source owner where required.
4. Transfer the approved state and required evidence.
5. Confirm destination ownership.
6. Resume operations only after safety and reconciliation checks.

## 6. Data Flow

Operational writes are committed to the owning service's database. Services publish domain events through an outbox or another reliable publication mechanism. Consumers process events idempotently and update their own projections.

Telemetry follows a separate high-volume path:

1. Receive and authenticate telemetry.
2. Validate schema, timestamp, identity, and sequence metadata.
3. Publish accepted records to regional Kafka topics.
4. Update current-state projections.
5. Persist historical data to S3 and selected operational indexes.
6. Detect anomalies and trigger authorized workflows.
7. Retain lineage from derived results to source events.

## 7. Consistency Strategy

Use strong transactional consistency within a service-owned PostgreSQL boundary. Use eventual consistency for cross-service projections and search indexes. Use explicit ownership, leases, fencing tokens, idempotency keys, command sequences, and reconciliation for distributed mission workflows.

Do not assume a distributed transaction across regional databases, Kafka, Redis, and S3. Prefer local transactions plus reliable events and compensating workflows.

## 8. Security and Governance

- Encrypt data in transit and at rest.
- Apply least-privilege service identities and scoped database roles.
- Separate operational commands from analytical read paths.
- Classify personal, location, safety, and commercially sensitive data.
- Redact or tokenize sensitive fields before broader analytical access.
- Record administrative access and policy changes.
- Apply retention, deletion, legal-hold, and residency rules by data category.
- Prevent unauthorized exports of drone routes, operator identity, and customer information.

## 9. Reliability and Recovery

Back up authoritative databases and test point-in-time restoration. Enable versioning and appropriate retention controls for critical S3 objects. Monitor Kafka consumer lag, failed object writes, projection freshness, database replication lag, and regional storage capacity.

After a regional incident, restore data and reconcile it against durable command records, telemetry, and external physical observations before resuming mission execution.

## 10. Design Targets and Validation

The architecture may be evaluated against planning targets of 10M+ registered drones, 5M active drones per day, up to 1M concurrent missions, and 10M+ telemetry/events per second. These are targets, not demonstrated capacity.

Validation requires workload modelling, partition-skew tests, recovery drills, telemetry replay benchmarks, database load tests, and end-to-end safety scenarios.

## 11. Related Documents

- `domain-data-model.md`
- `data-consistency-boundaries.md`
- `data-partitioning.md`
- `data-sharding.md`
- `data-retention.md`
- `data-replication.md`
- `backup-and-restore.md`
- `../04-distributed-systems/mission-ownership.md`
- `../04-distributed-systems/state-reconciliation.md`