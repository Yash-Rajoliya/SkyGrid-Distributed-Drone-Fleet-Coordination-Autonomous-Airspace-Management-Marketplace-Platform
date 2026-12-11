
# Architecture Scalability

## 1. Purpose

This document explains how the architecture can evolve to support increasing traffic, data volume, mission concurrency, and regional coverage.

Scalability is validated through workload-specific measurements. The existence of Kubernetes, Kafka, regional cells, or distributed services does not itself prove a capacity level.

## 2. Scaling Strategy

### Stateless request services
Scale horizontally where requests can be distributed safely and dependencies have sufficient capacity. Keep session or workflow authority out of local process memory.

### Stateful domain services
Scale through measured database tuning, partitioning, connection management, and clear ownership. Sharding should be introduced when simpler approaches no longer meet validated requirements.

### Event pipelines
Scale consumers within partition and ordering constraints. Monitor broker utilization, consumer lag, payload size, and downstream write capacity.

### Planning and optimization
Use bounded execution budgets, queues, concurrency limits, and workload-specific workers. Expensive planning tasks should not exhaust resources needed by core control workflows.

### Historical and analytical workloads
Use appropriate object storage and derived projections. Avoid unbounded scans of transactional databases for reporting workloads.

## 3. Requirements

- Define throughput and latency at each service boundary.
- Identify hot keys, skewed partitions, and high-contention entities.
- Apply backpressure and bounded queues.
- Establish capacity and scaling alerts.
- Measure resource efficiency as replicas increase.
- Reserve capacity for recovery and bursts.
- Keep safety and authorization semantics unchanged under load.
- Validate regional failure and rebalancing costs.

## 4. Partitioning

Choose partition keys based on the ordering and ownership requirements of the domain. Avoid assuming that one partitioning strategy fits telemetry, missions, fleet records, and analytics equally well.

Partition changes require migration, ordering, replay, and compatibility planning.

## 5. Scale Targets

The current planning envelope includes 10M+ registered drones, up to 1M concurrent missions, 10M+ events per second, 250K API requests per second, and 25K planning requests per second.

These are unverified targets. Actual acceptance requires documented request mix, regional distribution, payload assumptions, latency percentiles, error rates, cost, and benchmark evidence.

## 6. Bottleneck Analysis

Measure:
- CPU and memory saturation.
- Network bandwidth and connection limits.
- Database lock contention and query latency.
- Kafka partition throughput and consumer lag.
- Redis latency and eviction behavior.
- Planning queue depth and task duration.
- Storage growth and index maintenance.
- Cross-region call volume and latency.
- Retry amplification and error rates.

## 7. Scaling Without Correctness Loss

Load shedding, retries, cache use, and replication must preserve the authoritative ownership and safety model. A high-load condition must not cause a command to bypass validation or allow two owners to update the same mission.

## 8. Verification

Use steady-state, burst, stress, soak, skew, dependency-failure, and recovery workloads. Preserve reproducible inputs and report the measured limits and failure behavior.

## 9. Acceptance

A scaling claim is accepted only for the tested workload and deployment conditions. Reassess architecture when measurements identify bottlenecks or when target workloads materially change.
