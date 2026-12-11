# Load Shedding

## 1. Purpose

Load shedding rejects or defers work when demand exceeds safe processing capacity, preserving core service availability and protecting critical operations.

## 2. Admission Classes

Classify requests into:
- Emergency and safety-critical.
- Active mission control.
- Mission planning and scheduling.
- Customer-facing marketplace.
- Dashboards and operational search.
- Historical export and batch analytics.

Priority is a capacity policy, not permission to bypass authentication, authorization, or deterministic safety checks.

## 3. Shedding Policy

- Enforce tenant and regional quotas.
- Reject noncritical requests before queues grow without bound.
- Return explicit retry guidance where appropriate.
- Defer batch workloads during operational pressure.
- Limit expensive spatial and historical queries.
- Preserve durable evidence for rejected critical workflows.
- Avoid silently accepting work that cannot meet its safety or deadline requirements.

## 4. Safe Degradation

If a required safety dependency is unavailable, fail closed for the affected action. Do not replace missing authorization, expired policy, or stale telemetry with a permissive default.

## 5. Recovery

Use hysteresis and gradual admission recovery to avoid oscillation. Monitor rejection rate, queue age, critical-work latency, and downstream health.

## 6. Related Documents

- `backpressure.md`
- `circuit-breakers.md`
- `distributed-scheduling.md`