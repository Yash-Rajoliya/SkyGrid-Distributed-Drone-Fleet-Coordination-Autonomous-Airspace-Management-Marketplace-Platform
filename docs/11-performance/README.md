# Performance and Capacity

## Purpose

This directory defines the performance engineering approach for the Drone Fleet Coordination & Airspace Marketplace. It establishes how to model workload, estimate capacity, measure latency and throughput, scale services, and prevent performance regressions without compromising flight safety.

## Scope

The documentation covers:

- System-level performance architecture and workload modelling.
- Capacity forecasting and growth planning.
- API, telemetry, event-processing, database, and spatial-query performance.
- Route planning and fleet optimization.
- Caching, horizontal scaling, and controlled load shedding.
- Benchmarking, repeatability, and regression detection.

## Architecture Context

The platform uses AWS and Kubernetes/EKS, Go for core services, Python for AI and optimization workloads, React/TypeScript for the user interface, PostgreSQL/PostGIS for authoritative operational data, Kafka for event distribution, Redis for ephemeral hot state, S3 for historical data, and OpenSearch for analytics.

Regional cells isolate workload and failure domains. Performance measurements must be reported by service, region, cell, workload class, and operating mode where applicable.

## Engineering Principles

1. Measure before optimizing.
2. Define workload and latency distributions before selecting infrastructure.
3. Separate control-plane traffic from telemetry and analytics traffic.
4. Bound queues, concurrency, retries, caches, and computational budgets.
5. Scale stateless components horizontally where practical.
6. Protect database and broker capacity through admission control and backpressure.
7. Treat capacity estimates as hypotheses until validated by representative tests.
8. Preserve deterministic safety validation, command authorization, fencing, and auditability under load.
9. Keep performance testing separate from live flight operations unless explicitly authorized and controlled.
10. Report unknown or stale state honestly; never trade safety correctness for a faster response.

## Required Performance Evidence

Every production-bound service should have:

- A documented workload model.
- Explicit latency and throughput objectives approved by service owners.
- Resource utilization and saturation measurements.
- Load, stress, soak, and failure-mode test results appropriate to its risk.
- Scaling and overload behavior.
- A performance regression baseline.
- A rollback or mitigation plan for material regressions.

## Related Documentation

See `capacity-planning.md`, `load-model.md`, `api-performance.md`, `telemetry-throughput.md`, `event-processing-throughput.md`, `database-performance.md`, `spatial-query-performance.md`, `route-planning-performance.md`, `fleet-optimization-performance.md`, `caching-strategy.md`, `horizontal-scaling.md`, `load-shedding.md`, `benchmarking.md`, and `performance-regression.md`.

The `diagrams/` directory contains the system performance architecture and key capacity and scaling flows.