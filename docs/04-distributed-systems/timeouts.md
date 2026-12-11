# Timeouts

## 1. Purpose

Timeouts bound resource occupancy and prevent requests from waiting indefinitely for an unavailable dependency.

## 2. Timeout Types

- Connection establishment timeout.
- Request/response timeout.
- Database statement and transaction timeout.
- Message acknowledgement timeout.
- Workflow-step timeout.
- Command acknowledgement deadline.
- Overall caller deadline.

These deadlines serve different purposes and should not be collapsed into one arbitrary value.

## 3. Deadline Propagation

Propagate a deadline or remaining time budget across service calls. Downstream services should stop work when the deadline expires unless a durable workflow has explicitly taken ownership of continued processing.

## 4. Physical Command Semantics

A command acknowledgement timeout indicates that acknowledgement was not observed within the configured window. It does not prove that the drone did not receive or execute the command. Mark the outcome as unknown or pending reconciliation.

## 5. Timeout Selection

Choose values from measured latency distributions, network characteristics, service-level objectives, and operational risk. Safety-critical actions require conservative, domain-reviewed deadlines rather than values copied from unrelated APIs.

## 6. Cancellation and Cleanup

On timeout, release resources, cancel cancellable downstream work, and persist workflow state if continued reconciliation is required. Avoid leaving locks, reservations, or in-memory tasks indefinitely active.

## 7. Observability

Measure timeout rates by dependency and operation, deadline exhaustion, abandoned work, and the time from uncertain command outcome to reconciliation.

## 8. Related Documents

- `retries-and-backoff.md`
- `leases.md`
- `state-reconciliation.md`