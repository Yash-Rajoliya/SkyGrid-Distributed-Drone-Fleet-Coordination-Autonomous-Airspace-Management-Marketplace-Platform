# Retries and Backoff

## 1. Purpose

Retries recover from transient failures but can amplify overload or repeat non-idempotent effects. Retry policy must be bounded and operation-aware.

## 2. Retry Policy

Each remote operation defines:
- Maximum attempts or total retry budget.
- Per-attempt timeout.
- Overall deadline.
- Retryable error classes.
- Backoff algorithm and maximum delay.
- Jitter strategy.
- Idempotency requirements.
- Terminal failure and escalation behavior.

Use exponential backoff with jitter for eligible transient failures. Do not retry validation errors, authorization denials, expired commands, or deterministic safety rejections without a changed input or policy.

## 3. Retry Budgets

Use a bounded retry budget per request and service to avoid multiplying traffic during outages. Respect caller deadlines and propagate cancellation. A downstream service should not continue expensive work after the caller's useful deadline has expired.

## 4. Command Retry Semantics

Retransmit the same command identity when retrying delivery. If the outcome is unknown, reconcile before issuing a new command. A new physical action requires current authorization and safety validation.

## 5. Queue Consumers

Failed events may be retried with delay or moved to a dead-letter/quarantine path after bounded attempts. Preserve the original event, failure reason, consumer version, and attempt metadata. Redrive must be controlled and idempotent.

## 6. Observability

Track retry rate, attempts per request, exhausted budgets, delayed queue depth, dead-letter volume, and retry-induced load.

## 7. Related Documents

- `timeouts.md`
- `circuit-breakers.md`
- `backpressure.md`
- `../03-data/data-archival.md`