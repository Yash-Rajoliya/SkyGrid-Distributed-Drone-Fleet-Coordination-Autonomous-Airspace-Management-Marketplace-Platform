# Consistency Model

## 1. Purpose

This document defines the consistency guarantees exposed by the platform and the boundaries where weaker consistency is acceptable.

## 2. Consistency Classes

- **Transactional consistency:** atomic updates inside a service-owned database transaction.
- **Per-entity ordering:** ordered processing for a declared entity key or sequence scope.
- **Eventual consistency:** projections converge as events are consumed and retries complete.
- **Read-your-writes:** a caller can observe its own committed update through the authoritative service or a version-aware read path.
- **Bounded staleness:** a projection may be used only while it satisfies an explicit freshness threshold.
- **Reconciled state:** state confirmed by comparing authoritative records with external observations and command evidence.

## 3. Guarantees by Subsystem

| Subsystem | Expected guarantee |
|---|---|
| Mission database | Local transactional updates and version checks |
| Command sequence | Monotonic within its defined authority scope |
| Kafka topic partition | Ordered records within a partition |
| Redis projection | Potentially stale, rebuildable |
| OpenSearch | Eventually consistent search index |
| S3 archive | Durable object after successful write and verification |
| Cross-region reporting | Eventual consistency with source-region metadata |
| Physical command outcome | Uncertain until acknowledgement/evidence is reconciled |

## 4. Stale Reads

Every safety-sensitive consumer must define maximum acceptable age and source-quality conditions. If freshness cannot be verified, reject, defer, or move to a safe degraded mode. A timestamp alone is insufficient if the source clock is unreliable.

## 5. Cross-Service Updates

Use local transactions plus an outbox and idempotent consumers. For multi-service business processes, model a workflow with explicit steps, timeouts, compensations, and terminal failure states rather than pretending a distributed ACID transaction exists.

## 6. Versioning

Use aggregate versions, source sequences, ownership epochs, or event offsets as appropriate. These are not interchangeable: a database version protects an aggregate update, a command sequence protects execution order, and a lease epoch fences ownership.

## 7. Related Documents

- `idempotency.md`
- `exactly-once-vs-at-least-once.md`
- `state-reconciliation.md`
- `../03-data/data-consistency-boundaries.md`