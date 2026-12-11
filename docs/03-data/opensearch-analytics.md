# OpenSearch Analytics

## 1. Responsibility

OpenSearch supports operational search, telemetry exploration, dashboards, and analytical projections. It is not the authoritative store for missions, command state, authorization, or financial transactions.

## 2. Workloads

Potential workloads include:
- Search by drone, mission, region, or correlation ID.
- Recent telemetry exploration.
- Operational error and anomaly investigation.
- Mission timeline views.
- Aggregated operational metrics.
- Search over approved, privacy-filtered audit metadata.

High-cardinality metrics and strict time-series monitoring may be better served by a metrics system rather than general-purpose search.

## 3. Projection Pipeline

A projection consumer reads validated events or database change events, transforms them into indexed documents, and writes them idempotently. The document ID should be stable for immutable events. Mutable projections should carry source version or event sequence so older events cannot overwrite newer state.

## 4. Mapping and Index Design

- Define explicit mappings for known fields.
- Limit dynamic mapping for arbitrary payloads.
- Use time-based indexes or data streams where they fit the workload.
- Separate data with different retention, access, and query requirements.
- Avoid indexing every raw payload field.
- Preserve schema version, source reference, region, and ingestion timestamp.

## 5. Consistency and Freshness

Search results are eventually consistent. Every operational view that depends on indexed data should have an understood freshness envelope. Safety-critical decisions must query the authoritative service and current safety inputs rather than trusting a potentially stale search document.

## 6. Retention and Privacy

Use index lifecycle policies and field-level filtering. Restrict or remove sensitive coordinates and personal identifiers from broad search where full precision is unnecessary. Apply deletion workflows to both source data and derived indexes when required.

## 7. Failure and Rebuild

If indexing falls behind, monitor lag and preserve source events within configured retention. Rebuild indexes from authoritative records or archived events. Reindex into a versioned destination and switch aliases after validation; do not destroy the only usable index before the replacement is verified.

## 8. Operational Metrics

Monitor indexing latency, rejected documents, shard health, search latency, refresh behavior, storage utilization, mapping conflicts, consumer lag, and reindex duration.

## 9. Related Documents

- `data-access-patterns.md`
- `data-replication.md`
- `data-retention.md`
- `../02-architecture/data-plane.md`