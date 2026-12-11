# Database Selection

## 1. Decision Summary

The platform uses multiple storage technologies because transactional control, ephemeral state, event transport, historical retention, and analytical search have different access patterns. Each technology has a bounded responsibility.

## 2. Selection Matrix

| Technology | Selected role | Why it fits | Main limitation |
|---|---|---|---|
| PostgreSQL | Transactional system of record | ACID transactions, constraints, mature operations | Requires careful scaling and workload isolation |
| PostGIS | Spatial queries | Spatial indexes and geographic operators | Complex spatial queries need realistic benchmarks |
| Redis | Hot state and low-latency coordination aids | Fast reads/writes, TTLs, atomic primitives | Memory-bound; not the sole durable authority |
| Kafka | Event streaming | Partitioned durable log and consumer isolation | Ordering is scoped; lag and retention need management |
| S3 | Historical object storage | Durable, economical bulk storage and replay inputs | Object access is not a low-latency transactional query |
| OpenSearch | Search and analytical exploration | Full-text and indexed time-oriented queries | Eventual consistency and operational cost |
| Local memory | Temporary computation | Lowest latency | Lost on process restart; unsuitable for authority |

## 3. Selection Criteria

Evaluate each store by:
- Required consistency and transaction scope.
- Read/write throughput and latency distribution.
- Partitioning and query patterns.
- Data retention and deletion needs.
- Regional residency and replication requirements.
- Recovery objectives and operational complexity.
- Security controls and auditability.
- Cost at expected steady-state and peak load.
- Team expertise and observability support.

## 4. Why Not One Database?

A single relational database is valuable for transactional integrity but is not necessarily the best storage engine for high-volume telemetry replay, low-latency hot projections, or full-text operational exploration. Conversely, a cache or search index cannot replace transactional constraints and authoritative mission transitions.

The polyglot approach is justified only when each store has a clear owner and recovery path. Avoid adding a new technology without a measured requirement.

## 5. Consistency Boundaries

- PostgreSQL transactions provide local atomicity for owned records.
- Kafka provides ordered records within a partition, not a global order across all events.
- Redis provides low-latency operations but must not become an untracked second source of truth.
- S3 objects become durable archive artifacts only after successful write and verification.
- OpenSearch is a rebuildable projection and may lag its source.

## 6. Decision Review Triggers

Reassess technology choices when:
- Measured throughput exceeds the tested capacity envelope.
- Query patterns materially change.
- Regional isolation requirements change.
- Recovery objectives cannot be met.
- A selected store's cost or operational burden becomes disproportionate.
- A simpler architecture can satisfy the same verified requirements.

## 7. Related Documents

- `data-architecture.md`
- `postgresql-postgis.md`
- `redis-hot-state.md`
- `s3-data-lake.md`
- `opensearch-analytics.md`
- `../02-architecture/technology-decisions.md`