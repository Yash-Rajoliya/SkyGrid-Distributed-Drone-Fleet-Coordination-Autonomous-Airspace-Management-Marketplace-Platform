# API Performance

## 1. Purpose

Establish performance requirements and optimization practices for public, internal and operational APIs.

## 2. Endpoint Classification

Classify endpoints by semantics:

- Read-only queries.
- State-changing control-plane requests.
- Long-running planning or optimization jobs.
- Telemetry ingestion.
- Command submission and acknowledgement.
- Administrative and analytical requests.

Different classes require different latency budgets, rate limits, payload limits and overload behavior.

## 3. Latency Budget

For each endpoint, allocate the total request budget across gateway processing, authentication, application logic, database work, remote calls and serialization.

Use tracing to validate the budget. Do not sum independent percentile values as if they formed a mathematically valid end-to-end percentile.

Define objectives by endpoint and workload class. This document does not prescribe universal latency guarantees.

## 4. Request Efficiency

- Validate inputs before expensive operations.
- Bound payload sizes, pagination and nested query depth.
- Use explicit projections instead of loading entire records.
- Avoid N+1 database and service calls.
- Use bulk operations only when semantics and failure handling remain correct.
- Apply request deadlines and propagate remaining budgets downstream.
- Reuse connections and configure pools based on measured concurrency.
- Compress large responses when the CPU and network trade-off is favorable.
- Use asynchronous job APIs for computations that exceed interactive request budgets.

## 5. Correctness Under Retries

State-changing APIs must support idempotency where duplicate submissions are possible. The idempotency key must be scoped, persisted for an appropriate period, and bound to the request semantics.

An HTTP timeout does not prove that an operation failed. Return a durable operation identifier or expose a status endpoint for long-running work.

## 6. Pagination and Query Protection

Prefer cursor-based pagination for large, changing datasets where appropriate. Cap page sizes and enforce query complexity budgets. Spatial and historical queries should use dedicated query paths or read models rather than unrestricted scans of operational tables.

## 7. Rate Limiting and Admission

Apply limits by tenant, credential, endpoint class and infrastructure capacity. Preserve priority for approved safety and control workflows, but do not create an unbounded privileged path.

Return explicit overload responses and retry guidance where safe. Do not ask clients to retry physical command submission blindly.

## 8. Measurement

Measure request rate, success/error rate, latency distributions, request size, downstream time, connection-pool wait, throttling and per-tenant resource consumption.

## 9. Acceptance

A performance-sensitive API change requires representative tests, correctness tests, updated endpoint budgets when behavior changes, and evidence that overload behavior remains bounded.