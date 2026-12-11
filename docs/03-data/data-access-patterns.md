# Data Access Patterns

## 1. Purpose

This document defines supported read/write patterns and their consistency expectations across platform stores.

## 2. Command Query Separation

Operational writes pass through the owning service, which validates authorization and domain invariants before committing. Read paths may use purpose-built projections, provided they declare freshness and never replace authoritative validation for sensitive operations.

## 3. Common Patterns

### Authoritative read

Used when current domain truth is required. Read from the owning service's authoritative database or a verified current source.

### Cached read

Used for stable metadata or explicitly stale-tolerant views. Cache entries include version/freshness metadata and a defined fallback.

### Event-driven projection

Consumes Kafka events and writes a query-optimized representation. Consumers are idempotent, monitor lag, and support rebuilds.

### Spatial query

Uses PostGIS for candidate geographic filtering, followed by application-level checks for time, altitude, uncertainty, policy, and safety constraints.

### Historical query

Uses S3 datasets and analytical processing for large time ranges. OpenSearch may provide interactive search over selected fields.

### Write-through domain command

The owning service validates the request, commits authoritative state and an outbox record, and returns the resulting state/version. It does not claim that a physical drone action completed.

## 4. Forbidden Patterns

- Direct writes into another service's database.
- Using an OpenSearch result as final authorization evidence.
- Treating Redis hot state as durable mission truth.
- Reissuing physical commands merely because an event was replayed.
- Making safety decisions from unboundedly stale telemetry.
- Using a global database as an implicit cross-region transaction coordinator.
- Returning success for an archive before object verification completes.

## 5. API Response Semantics

For asynchronous physical operations, distinguish request accepted, command authorized, command dispatched, command acknowledged, and outcome reconciled. Use explicit operation IDs and status resources for long-running work.

## 6. Performance

Use pagination, bounded query ranges, selective projections, connection pooling, and backpressure. Apply quotas to expensive spatial queries and historical exports. Use read replicas for eligible workloads only after freshness semantics are understood.

## 7. Observability

Instrument query latency, cache hit ratio, projection lag, result freshness, database pool usage, archive lag, and error rates. Attach trace/correlation IDs without logging secrets or unnecessary personal data.

## 8. Related Documents

- `hot-state-model.md`
- `data-consistency-boundaries.md`
- `opensearch-analytics.md`
- `../02-architecture/service-boundaries.md`