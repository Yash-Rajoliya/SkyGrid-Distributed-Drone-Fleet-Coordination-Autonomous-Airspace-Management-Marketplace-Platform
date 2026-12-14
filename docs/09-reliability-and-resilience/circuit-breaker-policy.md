# Circuit Breaker Policy

## 1. Purpose

Circuit breakers prevent repeated calls to unhealthy dependencies from consuming resources and amplifying an outage.

## 2. States

- `CLOSED`: requests are allowed subject to ordinary limits.
- `OPEN`: requests are rejected quickly or handled by an explicitly approved fallback.
- `HALF_OPEN`: a limited number of probes evaluate whether recovery is sustainable.

The state machine and thresholds must be configured for the dependency and operation type.

## 3. Opening conditions

Possible signals include consecutive failures, elevated failure ratio, timeouts, latency saturation, and dependency-specific health signals. Use a meaningful sample window and avoid treating expected business rejections as infrastructure failures.

## 4. Half-open behavior

Limit concurrent probes and probe rate. Probes must be safe and must not cause physical side effects. Close the breaker only when the recovery criteria are satisfied; reopen it when failures recur.

## 5. Fallback rules

Fallback must be explicit and validated for the operation. Examples include returning a cached non-authoritative view with a freshness indicator, deferring optional analytics, or rejecting an operation whose authoritative dependency is unavailable.

A fallback may never convert a missing safety result, failed authorization, or unknown command outcome into approval.

## 6. Isolation and observability

Scope breakers by dependency and, where appropriate, region or operation class. Avoid a single breaker that unnecessarily blocks unrelated functions. Record state transitions, rejection counts, probe outcomes, and recovery latency.

## 7. Acceptance criteria

- Breakers have documented trip and recovery policies.
- Half-open probes are bounded and safe.
- Fallbacks preserve authority and correctness.
- Breaker state is observable and tested.
