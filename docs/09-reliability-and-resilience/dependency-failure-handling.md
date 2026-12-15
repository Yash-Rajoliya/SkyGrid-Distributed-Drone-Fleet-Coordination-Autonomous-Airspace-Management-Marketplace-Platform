# Dependency Failure Handling

## 1. Purpose

This document defines how services behave when databases, brokers, caches, external APIs, model endpoints, or telemetry providers are slow or unavailable.

## 2. Dependency contract

For each dependency, record:
- Criticality and owner.
- Connection and request timeout.
- Retryability and idempotency requirements.
- Expected error classes.
- Concurrency and connection limits.
- Circuit-breaker policy.
- Permitted fallback.
- Data consistency implications.
- Alerting and recovery procedure.

## 3. Failure handling

### PostgreSQL/PostGIS

Use bounded connection pools, query timeouts, and transaction limits. If authoritative state cannot be safely read or updated, reject or defer the affected mutation. A cache must not fabricate authoritative ownership.

### Kafka

Use bounded producer buffering, delivery timeouts, and consumer backpressure. Preserve event identity and durable workflow state. Do not assume an event was published merely because a client timed out.

### Redis

Treat cached state as disposable unless a specific durable contract explicitly says otherwise. On cache loss, rebuild from authoritative sources with rate limits and version checks.

### S3 and historical storage

Separate operational requests from historical archival paths. Persist retryable archival work durably where required; avoid blocking safety-critical operations on noncritical analytics retention when approved policy permits decoupling.

### Model-serving and optimization

Return a typed failure or a validated fallback. Do not retry indefinitely, and do not turn an unavailable model into an automatic approval.

### External notification and payment providers

Use idempotency keys and durable outbox/workflow patterns where appropriate. Reconcile ambiguous external side effects before retrying.

## 4. Dependency recovery

1. Confirm the dependency is stable.
2. Test a bounded recovery probe.
3. Gradually restore traffic.
4. Reconcile missed events and pending side effects.
5. Rebuild projections and caches.
6. Monitor latency, saturation, errors, and duplicate handling.
7. Close the incident only after correctness checks pass.

## 5. Acceptance criteria

Every critical dependency has documented timeouts, failure behavior, recovery steps, and an owner. Optional dependency failure cannot bypass authorization or safety validation.
