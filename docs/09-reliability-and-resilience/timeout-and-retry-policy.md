# Timeout and Retry Policy

## 1. Purpose

Timeouts bound resource consumption. Retries recover from transient failures. Incorrect retry behavior can amplify outages or duplicate side effects, so both must be operation-specific.

## 2. Timeout layers

Define budgets for:
- Client request.
- Gateway and service processing.
- Database query and transaction.
- Outbound dependency call.
- Agent workflow and model inference.
- Queue delivery and consumer processing.
- End-to-end mission workflow stages.

A child operation must fit within the remaining end-to-end deadline. A timeout at one layer should not cause every upstream layer to independently restart the full budget.

## 3. Retry eligibility

Retry only when:
- The error is classified as transient.
- The operation is safe to retry or protected by idempotency.
- The retry fits the remaining deadline and retry budget.
- The dependency is not known to be persistently unhealthy.
- The request remains authorized and context remains valid.

Do not retry validation failures, permanent authorization denials, expired commands, or deterministic safety rejections.

## 4. Backoff and jitter

Use bounded exponential backoff with jitter and a maximum attempt count. Avoid synchronized retries across replicas. Respect `Retry-After` or equivalent provider guidance when applicable and safe.

## 5. Ambiguous outcomes

A timeout does not establish that a mutation failed. For database transactions, use durable transaction outcomes and idempotency records. For external side effects, query provider status or reconcile receipts. For physical commands, inspect command identity, acknowledgments, sequence, and trusted telemetry before taking further action.

## 6. Budget ownership

The service that owns the operation defines the retry policy. Callers should not layer aggressive retries over dependency-level retries. Shared budgets and cancellation must propagate through the call graph.

## 7. Acceptance criteria

- Timeouts are explicit and observable.
- Retries are bounded and jittered.
- Side effects are idempotent or reconciled.
- Deadline exhaustion produces a typed outcome.
- Physical commands are never blindly replayed.
