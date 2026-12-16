
# ADR-002: Kafka for Event Streaming

- **Status:** Accepted
- **Decision type:** Messaging and event architecture

## Context

The platform produces high-volume events from mission state changes, fleet updates, telemetry processing, reservations, command receipts, and operational workflows. Producers and consumers must evolve independently while supporting replay, controlled fan-out, backpressure, and fault recovery.

## Decision

Use Kafka as the primary event-streaming backbone within each regional cell.

Define topics, schemas, partition keys, retention, replication, access controls, and consumer ownership as versioned configuration. Use an event envelope containing event identity, event type, schema version, producer, timestamp, correlation identifiers, tenant or organization scope where appropriate, and provenance metadata.

Use transactional outbox patterns when a domain-state change and event publication must remain consistent. Consumers must be idempotent and track processing progress. Use dead-letter handling for events that cannot be processed safely.

Regional event streams remain regionally owned unless an explicitly approved replication design defines security, ordering, residency, and failure semantics.

## Alternatives Considered

1. **Direct synchronous service calls only:** Simple for request-response interactions but tightly couples services and complicates fan-out and replay.
2. **Cloud-native queues for all events:** Useful for many asynchronous workloads, but the selected platform needs ordered partitions and retained event streams for multiple independent consumers.
3. **Database polling:** Can be viable for small workloads but may create contention and latency as event volume and consumer count grow.

## Consequences

### Positive

- Decouples event producers and consumers.
- Supports partitioned consumption, retained history, and replay within configured limits.
- Enables independent projections for analytics, historical storage, and operational workflows.

### Negative and Risks

- Requires partition, schema, retention, and consumer-lag management.
- Ordering is scoped to a partition, not globally guaranteed across the platform.
- Retention and replication settings determine recoverability and durability.
- Duplicate delivery and reprocessing remain possible.

## Delivery Semantics

The baseline is at-least-once processing with idempotent consumers. Kafka transactions can provide useful guarantees within supported Kafka boundaries, but do not make external physical actions, payment operations, or cross-database workflows exactly once.

A replay must not automatically reproduce a drone command. Physical outcomes must be reconciled from the command ledger, receipts, and trusted telemetry.

## Validation Criteria

- Topic and schema ownership is documented.
- Consumers tolerate duplicates and schema evolution.
- Lag, partition imbalance, broker health, and dead-letter rates are observable.
- Retention, replication, and recovery behavior are tested.
- Access controls and sensitive-data handling are reviewed.

## Review Triggers

Reassess if event volume, ordering needs, regional boundaries, operational cost, or delivery guarantees change.

## Related Decisions

- ADR-003: PostgreSQL for Control-Plane State
- ADR-005: S3 for Historical Data
