
# Latency Requirements

## 1. Purpose

This document defines how latency should be measured and controlled across APIs, planning, telemetry, event processing, and command workflows.

A latency target is meaningful only when its start point, end point, workload, percentile, and failure conditions are defined.

## 2. Latency Categories

| Category | Measurement boundary |
|---|---|
| API latency | Request received at the defined API boundary to response emitted |
| Service processing latency | Work entering a service to completion of its local operation |
| Dependency latency | Remote request initiation to validated response or timeout |
| Planning latency | Planning request accepted to candidate result returned |
| Conflict-evaluation latency | Conflict assessment request to result produced |
| Telemetry ingestion latency | Message received at the defined ingress boundary to durable acceptance |
| Event processing latency | Event becoming available to a consumer to successful processing |
| Command-delivery latency | Command becoming eligible for delivery to the defined delivery acknowledgment |
| End-to-end mission latency | A specified workflow start event to its defined completion milestone |

These categories are not interchangeable. Command delivery acknowledgment does not prove physical action completion.

## 3. Requirements

### LAT-001 — Defined boundaries
Each latency metric MUST document its start event, end event, units, and measurement location.

### LAT-002 — Distribution reporting
Latency-sensitive services MUST report distributions or percentiles rather than relying only on averages.

### LAT-003 — Deadline propagation
Synchronous request paths SHOULD propagate deadlines and avoid work that can no longer meet the request's validity window.

### LAT-004 — Bounded planning
Planning and optimization requests MUST have bounded execution, resource, and queueing policies.

### LAT-005 — Queue visibility
Asynchronous pipelines MUST expose queue depth, consumer lag, and processing delay where applicable.

### LAT-006 — Command expiry
Commands MUST be checked against their expiry and applicable freshness constraints before execution eligibility is granted.

### LAT-007 — Latency under failure
Performance tests MUST evaluate latency and error behavior during relevant dependency failures and overload conditions.

## 4. Target Definition

Numerical targets such as p50, p95, p99, maximum execution time, or deadline-miss ratio must be set by service-level requirements. This document does not invent universal latency figures for all workflows.

Targets should be established from:
- Operational safety and timing constraints.
- User expectations.
- Network and regional topology.
- Expected request mix and payload size.
- Dependency latency distributions.
- Resource limits and cost.
- Failure and degraded-mode requirements.

## 5. Critical-Path Design

Latency-sensitive operational paths should avoid unnecessary global round trips, expensive analytics queries, synchronous notifications, and unbounded AI inference.

A critical command path must not skip mandatory checks merely to meet a latency target. If required validation cannot finish within the allowed deadline, the workflow must follow its defined rejection, expiry, or safe-degradation behavior.

## 6. Benchmark Requirements

Every benchmark must record:
- Code and configuration revision.
- Deployment region and topology.
- Hardware and resource allocation.
- Concurrency and arrival pattern.
- Payload size and request distribution.
- Warm-up and test duration.
- Latency percentiles and error rate.
- Saturation and queueing behavior.
- Dependency and fault conditions.

## 7. Acceptance

A latency requirement passes only when the specified percentile or deadline criterion is satisfied under the approved workload and the associated correctness and error-rate criteria also pass.
