
# Consistency Requirements

## 1. Purpose

This document defines how authoritative state, derived projections, asynchronous events, and cross-service workflows maintain correctness despite concurrency, retries, delays, and regional failures.

The platform does not assume that every component observes a single globally consistent snapshot.

## 2. Consistency Principles

1. Every authoritative entity has a defined write owner.
2. State transitions are validated by the owning domain.
3. Derived projections may lag and must expose freshness where it matters.
4. Event delivery may be duplicated or delayed.
5. Physical outcomes must be reconciled using suitable evidence.
6. Cross-region coordination must have explicit ownership and conflict-resolution rules.

## 3. Requirements

### CONS-001 — Authoritative writes
Only the designated owner may commit authoritative updates to an entity.

### CONS-002 — Concurrent modification
State-changing operations MUST detect conflicting updates through transactions, version checks, locking, or equivalent controls appropriate to the domain.

### CONS-003 — Idempotency
Retryable operations MUST define how duplicate requests are recognized and how their results are returned.

### CONS-004 — Event ordering
Each event stream MUST document its required ordering boundary and partition strategy. Consumers MUST NOT assume global ordering unless a specific protocol provides it.

### CONS-005 — Projection freshness
Read models MUST document expected lag and behavior when stale data could affect an operation.

### CONS-006 — Ownership fencing
Mission ownership MUST prevent a stale owner from committing updates after its authority has expired or transferred.

### CONS-007 — Cross-service workflow state
Long-running workflows MUST persist sufficient progress and recovery information to reconcile partial completion.

### CONS-008 — External outcomes
A timeout from an external provider or drone connection MUST NOT automatically be interpreted as proof that the operation failed.

## 4. Storage Semantics

- **PostgreSQL/PostGIS:** transactional and spatial state for domains assigned to those stores.
- **Redis:** cache and ephemeral state with explicit expiration and reconstruction rules.
- **Kafka:** durable event transport within the configured retention and replication guarantees.
- **S3:** historical objects and selected replay artifacts.
- **OpenSearch:** derived search and analytical projections.

These stores serve different roles. A cache entry, Kafka message, or search index document must not silently override the authoritative domain record.

## 5. Transactional Boundaries

A transaction may protect state within one authoritative database boundary. A sequence of transactions across independent services is not automatically atomic.

Where a workflow crosses service boundaries, use persisted workflow state, idempotent steps, durable event publication, and compensation or reconciliation as appropriate.

The transactional outbox pattern SHOULD be used when a committed state change must reliably produce a corresponding event and dual writes would risk inconsistency.

## 6. Regional Consistency

Regional cells should own clearly defined state and workflows. Cross-region operations require an explicit protocol for ownership, replication, and reconciliation.

A regional partition must not result in two independent cells believing they can authoritatively control the same mission. When ownership cannot be established safely, the affected workflow must remain blocked or enter its documented recovery state.

## 7. Physical-World Consistency

The platform's database state may differ temporarily from the drone's actual physical state because messages can be delayed or lost. Command acknowledgments, telemetry, and other evidence must be interpreted according to the protocol.

The system must distinguish:
- Command accepted.
- Command sent.
- Command acknowledged.
- Action observed.
- Outcome verified.

## 8. Verification

Test consistency using concurrent writes, duplicate requests, reordered events, delayed consumers, stale caches, ownership expiry, regional partitions, and unknown external outcomes.

## 9. Acceptance

A consistency guarantee is accepted only when its scope, failure assumptions, authoritative owner, and verification evidence are documented. The term “exactly once” must not be used without defining the boundary and the actual guarantee.
