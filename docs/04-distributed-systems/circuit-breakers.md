# Circuit Breakers

## 1. Purpose

Circuit breakers prevent repeated calls to a failing dependency from exhausting local resources and spreading failure.

## 2. States

- **Closed:** requests flow and failures are measured.
- **Open:** calls fail fast or use a safe fallback.
- **Half-open:** a limited number of probes test recovery.

Transitions should be based on a configurable failure window, minimum sample size, open duration, and probe policy.

## 3. Fallback Rules

A fallback is valid only if it preserves correctness and safety. Examples include cached noncritical reference data or an explicit “temporarily unavailable” response. Stale location, authorization, or safety data must not be used as a silent substitute for current authoritative state.

## 4. Scope

Use separate breakers for distinct dependencies and operation classes so one unhealthy downstream does not block unrelated traffic. Avoid a single global breaker that creates a system-wide failure domain.

## 5. Interaction with Retries

Retries and circuit breakers must be coordinated. Aggressive retries against an open breaker waste resources; immediate retries after a half-open failure can prolong an outage.

## 6. Monitoring

Expose breaker state, transition count, rejected calls, probe success, and fallback use. Alert on prolonged open states for dependencies required by critical workflows.

## 7. Related Documents

- `retries-and-backoff.md`
- `timeouts.md`
- `load-shedding.md`