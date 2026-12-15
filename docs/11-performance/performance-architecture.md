# Performance Architecture

## 1. Purpose

Define the architectural boundaries that allow the platform to sustain high event rates and concurrent mission workloads while protecting command correctness and safety.

## 2. Workload Classes

| Workload class | Examples | Primary concern |
|---|---|---|
| Interactive control plane | Mission creation, fleet configuration, pilot assignment | Predictable response time and correctness |
| Safety-critical evaluation | Geofence, separation, battery, weather and authorization checks | Bounded execution and fail-safe behavior |
| Command delivery | Signed command dispatch and acknowledgement | Ordering, expiry, idempotency and outcome verification |
| Telemetry ingestion | Position, battery, health, status and sensor events | Sustained throughput and freshness |
| Event processing | Kafka consumers, enrichment and projections | Lag, processing rate and replayability |
| Spatial computation | Airspace intersection and route feasibility | Bounded geometry cost |
| Optimization | Assignment, balancing and charging schedules | Compute budgets and solution quality |
| Analytics | Historical queries and dashboards | Isolation from operational workloads |
| Simulation | Synthetic fleets, scenarios and replay | Reproducibility and resource isolation |

Each workload class should have its own resource budget, concurrency controls, queue policy, and service objectives.

## 3. Logical Architecture

- **API gateway:** authentication, request limits, routing and admission control.
- **Core Go services:** fleet, mission, airspace, reservation and command orchestration.
- **Safety engine:** deterministic validation with bounded inputs and explicit decision outcomes.
- **Telemetry gateway:** protocol validation, authentication, normalization and durable event publication.
- **Kafka:** partitioned event transport and consumer isolation.
- **PostgreSQL/PostGIS:** authoritative transactional and spatial state.
- **Redis:** short-lived, rebuildable hot state and selected cache entries.
- **Python workers:** route optimization, planning candidates and fleet optimization.
- **S3/OpenSearch:** historical retention and analytical access.
- **Observability stack:** metrics, logs, traces, profiles and benchmark evidence.

## 4. Critical-Path Protection

The critical command path is:

`Decision → Policy Evaluation → Safety Validation → Authorization → Signing → Dispatch → Telemetry/Receipt → Outcome Verification`

The system may optimize implementation, indexing, serialization and scheduling, but it must not omit or silently weaken any mandatory stage.

AI-generated decisions remain advisory. If a required safety dependency is unavailable or returns an indeterminate result, the command policy must follow the approved safe behavior rather than treating missing validation as approval.

## 5. Isolation and Resource Budgets

Use separate deployments, queues, worker pools or node pools when workloads have materially different resource profiles. In particular:

- Prevent analytics queries from exhausting the operational database.
- Prevent optimization jobs from starving safety and command services.
- Prevent a single tenant or fleet from monopolizing shared partitions or workers.
- Limit payload size, request fan-out, geometry complexity and optimization search budgets.
- Bound in-flight work and apply backpressure before memory exhaustion.

## 6. Performance Signals

Measure request rate, successful completion rate, latency distributions, error rate, queue depth, consumer lag, freshness, saturation, cache hit ratio, database lock waits, connection-pool pressure, optimizer completion rate, and safety-evaluation outcomes.

Use p50, p95, p99 and maximum observed latency where useful. Percentiles must include the measurement window, sample count and workload profile.

## 7. Failure Behavior

Performance degradation must be visible and controlled. The platform should reject excess work, degrade optional features, defer noncritical analytics, and preserve safety controls. It must not silently accept stale authorization, expired commands or invalid resource reservations to improve availability.

## 8. Validation

Validate architecture decisions with representative benchmarks, load tests, soak tests, failure injection and production-like telemetry distributions. Record environment, versions, datasets, resource limits and test configuration so results can be reproduced.