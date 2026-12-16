# Workflow Retries

## 1. Purpose

Workflow retries recover from transient failures without turning dependency instability into unbounded load or repeating unsafe effects.

Retries are configured per activity and error class rather than applied universally.

## 2. Failure classification

Classify activity outcomes as:

- Retryable transient failure.
- Rate limited or overloaded.
- Permanent validation or authorization rejection.
- Expired request.
- Dependency unavailable.
- Unknown external outcome.
- Workflow or data invariant violation.
- Security or integrity failure.

Unknown outcomes require reconciliation when a retry could duplicate a side effect.

## 3. Retry policy

Each policy defines:

- Maximum attempts.
- Maximum elapsed retry window.
- Initial and maximum delay.
- Backoff strategy and jitter.
- Retryable error categories.
- Request or command expiry.
- Cancellation behavior.
- Escalation threshold.
- Idempotency requirements.

Values are configured from service SLOs, provider contracts, and risk analysis; no universal retry count or delay is prescribed here.

## 4. Backoff and load control

Use exponential or another justified bounded backoff with jitter. Respect provider retry hints where appropriate. Apply concurrency limits and circuit breakers to avoid retry storms.

Retries must not exceed the remaining business deadline. When a request expires, the workflow follows the defined expiry transition instead of retrying indefinitely.

## 5. Idempotent activities

An activity should use a stable idempotency key for the logical operation across retries. The key must be scoped and retained long enough to cover the supported retry and recovery horizon.

The activity's deduplication contract must specify how a repeated request returns the prior result and how conflicting requests are handled.

## 6. External side effects

For payments and third-party APIs, use provider idempotency where supported and reconcile uncertain outcomes. For physical commands, event retry or workflow retry does not imply command retransmission is safe.

A command must be re-evaluated against current ownership, authorization, expiry, sequence, and safety policy before a new command intent is created.

## 7. Retry exhaustion

When retries are exhausted, transition to a documented outcome such as `FAILED`, `RECOVERY_REQUIRED`, `RECONCILIATION_REQUIRED`, or `MANUAL_INTERVENTION_REQUIRED`.

Do not collapse a policy rejection or unknown physical outcome into a generic retryable error.

## 8. Observability

Track attempts, delay, exhausted retries, error category, dependency, and workflow age. Keep sensitive values out of metrics and routine logs.

## 9. Testing

Test retry storms, jitter distribution, provider rate limits, duplicate activity execution, retry exhaustion, deadline interactions, and recovery after worker restart.