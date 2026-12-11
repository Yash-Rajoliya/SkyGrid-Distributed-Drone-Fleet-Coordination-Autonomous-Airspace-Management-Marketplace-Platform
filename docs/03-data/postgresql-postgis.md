# PostgreSQL and PostGIS

## 1. Responsibility

PostgreSQL is the authoritative transactional store for service-owned control-plane and domain records. PostGIS supports geographic and spatial operations for fleets, airspace, routes, restrictions, and reservations.

PostgreSQL is not the global database for all services. Ownership may be implemented through separate databases or tightly controlled service-owned schemas, depending on deployment stage.

## 2. Workload Categories

- Entity registration and lifecycle transitions.
- Mission state and approved route references.
- Fleet membership and assignment history.
- Airspace volumes, restrictions, and reservation windows.
- Marketplace listings, reservations, and settlement references.
- Idempotency records and transactional outbox entries.
- Audit records and metadata needed for compliance.
- Archive manifests and data catalog metadata.

High-volume raw telemetry should generally be streamed and archived rather than synchronously inserted into the same transactional workload as mission control.

## 3. Transaction Boundaries

Keep transactions short and local to the owning service. A mission state transition should atomically update the authoritative state, append the transition record, and write an outbox event where the schema and workload permit.

Do not hold database transactions open while calling drones, remote services, or slow external systems.

## 4. Spatial Data

Every spatial column must define its intended semantics:
- Geometry type and dimensionality.
- Coordinate reference system/SRID.
- Whether coordinates represent a point, path, polygon, or volume footprint.
- Altitude reference and units, if altitude is represented.
- Validity interval for time-dependent restrictions.
- Validation rules for malformed or out-of-bound coordinates.

A 2D geographic polygon alone does not represent a complete 4D airspace conflict model. Altitude and time constraints must be modelled explicitly.

## 5. Indexing

Use B-tree indexes for identifier and status lookups, GiST indexes for appropriate spatial queries, and time-oriented indexes for recent operational records. Consider composite indexes only after inspecting query plans and production-like distributions.

## 6. Concurrency and Isolation

Use constraints and optimistic version checks to prevent lost updates. Apply row-level locks only for short, well-defined critical sections. Serializable isolation may be appropriate for particular invariants, but should be chosen based on measured contention and retry handling.

Mission ownership must also be protected by fencing tokens or equivalent epochs. A database lock alone is not sufficient to prove that a distributed owner remains current after a partition or long pause.

## 7. Availability and Recovery

Use regional high availability, automated backups, point-in-time recovery, and tested restore procedures. Replicas can improve read capacity but introduce lag; a replica must not be used to make safety-critical decisions that require the latest authoritative state unless freshness is verified.

## 8. Migration Practices

- Use versioned migration files.
- Prefer additive schema changes during rolling deployments.
- Backfill in bounded, observable batches.
- Verify indexes and constraints before removing old fields.
- Test migrations on representative data volumes.
- Keep rollback or forward-fix procedures documented.

## 9. Operational Metrics

Monitor transaction latency, lock waits, deadlocks, connection pool saturation, replication lag, storage growth, vacuum health, index bloat, backup completion, and restore test results.

## 10. Related Documents

- `physical-data-model.md`
- `data-partitioning.md`
- `data-sharding.md`
- `backup-and-restore.md`
- `../04-distributed-systems/mission-ownership.md`