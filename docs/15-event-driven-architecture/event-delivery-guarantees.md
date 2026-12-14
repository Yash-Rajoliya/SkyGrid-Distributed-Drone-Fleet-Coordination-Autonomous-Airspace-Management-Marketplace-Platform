# Event Delivery Guarantees

## 1. Purpose

This document defines the delivery model and failure semantics for event publication and consumption.

The default model is **at-least-once delivery with idempotent processing**. Exactly-once behavior may be available within narrowly defined broker transactions, but it does not automatically extend to PostgreSQL, payment providers, external APIs, or physical drone effects.

## 2. Delivery stages

An event passes through distinct stages:

1. Domain transaction committed.
2. Outbox record made durable, where the outbox pattern is used.
3. Broker acknowledges publication.
4. Consumer receives the event.
5. Consumer validates and processes it.
6. Consumer commits its business state and deduplication record.
7. Consumer offset or acknowledgement advances.

Each stage has a distinct failure boundary. Monitoring should expose lag and failure at the relevant stage.

## 3. Duplicate scenarios

Duplicates can occur when:

- A publisher retries after an uncertain broker acknowledgement.
- A publisher crashes after publishing but before recording success.
- A consumer commits business state but crashes before offset advancement.
- A consumer's acknowledgement is lost.
- Replay intentionally reintroduces retained events.

Duplicate delivery is normal in an at-least-once design. Consumers must not rely on delivery count being exactly one.

## 4. Consumer commit strategy

When business state and deduplication data share a transactional database, commit both atomically. Advance the broker offset only after the database transaction succeeds.

If a consumer performs an external side effect, use the provider's idempotency key or a durable effect ledger and reconciliation. A local database transaction cannot atomically commit an unrelated provider's operation.

## 5. Ordering and consistency

Delivery guarantees do not imply business ordering. Validate aggregate versions, sequence numbers, and ownership epochs where applicable.

A consumer must not treat receipt time as proof of event recency. Delayed telemetry or cross-region replication can deliver an old observation after a newer one.

## 6. Criticality classes

Each topic or event family should define its criticality and response:

- **Safety/control critical:** Fail closed or mark state indeterminate when essential evidence is unavailable.
- **Business critical:** Retry within a bounded policy and reconcile uncertain outcomes.
- **Operational:** Preserve enough evidence to diagnose and recover without overwhelming the system.
- **Analytical:** May tolerate delay or rebuild from retained source data if the contract allows it.

These classes guide handling but do not replace domain-specific safety analysis.

## 7. Broker transactions

Broker-level transactions can atomically publish records and commit offsets within the supported broker scope. They do not automatically include external databases or physical systems. Use them only when their scope and failure behavior are clearly understood.

## 8. Physical actions

Events are not physical commands. If an event triggers a workflow that may issue a drone command, the workflow must independently verify mission ownership, authorization, command sequence, expiry, policy version, and deterministic safety gates.

An uncertain command outcome must be reconciled using trusted receipts and telemetry. Do not republish or replay a command merely because an event or acknowledgement is missing.

## 9. Monitoring

Track publish failures, duplicate rates, consumer retries, commit failures, processing latency, lag, DLQ volume, and reconciliation backlog. Alert thresholds must be defined against workload-specific SLOs and safety requirements.

## 10. Verification

Integration tests must inject crashes before and after each commit boundary and verify that the result is either safely retried, deduplicated, or explicitly marked for reconciliation.