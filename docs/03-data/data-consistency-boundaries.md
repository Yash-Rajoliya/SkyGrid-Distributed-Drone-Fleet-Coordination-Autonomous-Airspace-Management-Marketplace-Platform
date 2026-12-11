# Data Consistency Boundaries

## 1. Purpose

This document defines where strong consistency is required, where eventual consistency is acceptable, and how the platform behaves when projections lag or services become unreachable.

## 2. Consistency Matrix

| Boundary | Required behavior |
|---|---|
| One service's authoritative relational state | Transactional consistency within the local database transaction |
| Mission state transition and transition history | Atomic within the owning service where feasible |
| Mission transition and event publication | Reliable outbox or equivalent recoverable publication |
| Cross-service read model | Eventual consistency with visible freshness metadata |
| Redis projection | Eventual and rebuildable |
| OpenSearch index | Eventual and rebuildable |
| S3 archival completion | Explicit confirmation and integrity verification |
| Command sequencing | Enforced by the authoritative command boundary |
| Mission ownership | Lease/epoch plus fencing at authoritative write and command boundaries |
| Regional failover | Reconciliation before resuming physical operations |

## 3. Strong Consistency Scope

Strong consistency is appropriate for invariants that must be committed together within one ownership boundary, including unique reservation decisions, mission state transitions, scoped idempotency, and command sequence allocation.

Avoid distributed transactions spanning multiple services or storage systems. Use explicit workflows and compensating actions for cross-domain operations.

## 4. Eventual Consistency Scope

Dashboards, search, analytics, noncritical notifications, and historical compaction can tolerate bounded lag if that lag is visible and monitored. A projection's timestamp should not be mistaken for the source event's timestamp.

## 5. Stale Data Policy

Every consumer must classify whether stale data is:
- Safe for display with a stale indicator.
- Safe for approximate analytics.
- Safe only after revalidation.
- Unsafe for authorization, planning, or physical command execution.

Safety-sensitive workflows must fail closed when required freshness cannot be established.

## 6. Outbox and Consumer Processing

A service can atomically write domain state and an outbox record in its local transaction. A publisher sends outbox records to Kafka and marks publication progress. Consumers maintain idempotency state so redelivery does not duplicate business effects.

The outbox does not guarantee that every downstream consumer has completed processing; each consumer's progress and lag must be monitored separately.

## 7. Reconciliation

When events are delayed, duplicated, or reordered, compare authoritative state, transition history, command receipts, telemetry sequences, and current external observations. Record discrepancies and their resolution. Do not overwrite evidence merely to force systems into agreement.

## 8. Related Documents

- `data-access-patterns.md`
- `data-replication.md`
- `../04-distributed-systems/consistency-model.md`
- `../04-distributed-systems/exactly-once-vs-at-least-once.md`
- `../04-distributed-systems/state-reconciliation.md`