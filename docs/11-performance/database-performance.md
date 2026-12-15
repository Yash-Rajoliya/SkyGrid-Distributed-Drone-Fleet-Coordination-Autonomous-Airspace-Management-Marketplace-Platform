# Database Performance

## 1. Purpose

Optimize PostgreSQL/PostGIS and other data stores while preserving authoritative state, transactional correctness and regional ownership.

## 2. Data-Store Responsibilities

- **PostgreSQL/PostGIS:** authoritative operational entities, reservations, mission state and spatial records.
- **Redis:** ephemeral, rebuildable hot state and selected cache entries.
- **S3:** historical telemetry, exports and replay artifacts.
- **OpenSearch:** analytical search and operational exploration, not the source of truth for mission authorization.

## 3. Query Engineering

Use representative query plans and production-like data distributions. Inspect index usage, row estimates, actual rows, join strategy, sort cost, buffer reads, lock waits and execution time.

Avoid fetching unused columns, unbounded result sets and per-record query loops.

## 4. Indexes

Use indexes aligned with actual filters, joins, sort order and spatial operators. Indexes increase write cost and storage usage, so every index should have a clear workload justification.

For PostGIS, validate geometry type, spatial reference system, index selectivity and the actual spatial predicate. A spatial index narrows candidate rows; exact geometry evaluation may still be required.

## 5. Transactions and Contention

Keep transactions short. Avoid holding locks while calling remote services or performing optimization. Use explicit concurrency-control mechanisms for exclusive resources such as airspace slots and mission ownership.

Never replace a required atomic reservation or authorization check with a stale cache read for performance.

## 6. Connection Pools

Size application pools against database connection capacity, workload concurrency and transaction duration. Many application replicas can collectively overload a database even if each local pool appears reasonable.

Track pool wait time, active connections, idle connections, transaction age and saturation.

## 7. Partitioning and Retention

Partition high-volume telemetry or event-derived tables when measured access patterns and retention needs justify it. Define partition creation, archival and deletion workflows, including recovery behavior.

## 8. Read Isolation

Use read replicas or analytical stores only for workloads that can tolerate their consistency characteristics. Safety and authorization decisions must use the appropriate authoritative version and freshness guarantees.

## 9. Operational Practices

Use controlled migrations, query-plan regression checks, backup/restore testing, vacuum and bloat monitoring, and index maintenance. Validate performance after schema or query changes with representative data volumes.

## 10. Acceptance

Demonstrate acceptable latency and correctness under concurrency, hot-key contention, connection exhaustion, failover and recovery. Document the exact database version, dataset size and configuration used in benchmarks.