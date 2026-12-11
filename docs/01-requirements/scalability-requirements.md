
# Scalability Requirements

## 1. Purpose

This document defines how the platform should grow in workload, data volume, regional coverage, and concurrency without losing correctness or operational control.

Scalability is a design and verification objective, not a claim that the reference architecture has achieved any particular throughput.

## 2. Scaling Dimensions

The platform must evaluate at least these workload dimensions independently:

- Registered drones and fleet membership.
- Active drones and telemetry-producing devices.
- Concurrent missions and mission-state transitions.
- API request rate and request concurrency.
- Route-planning and conflict-evaluation requests.
- Telemetry events per second and average payload size.
- Kafka topic partitions, consumer lag, and retention.
- Spatial queries and concurrent reservation requests.
- Historical storage growth and analytical query volume.
- Regional cell count and cross-region coordination traffic.

## 3. Functional Requirements

### SCAL-001 — Horizontal scaling
Stateless services SHOULD support horizontal scaling where their workload and dependency limits permit it.

### SCAL-002 — Partitioning
High-volume state and event streams MUST define partition keys that preserve the ordering required by their domain.

### SCAL-003 — Hot-key management
The design MUST identify entities or partitions that could create hot spots, such as highly active fleets, mission aggregates, or telemetry sources.

### SCAL-004 — Backpressure
Ingestion and processing components MUST implement explicit backpressure or load shedding when downstream capacity is insufficient.

### SCAL-005 — Independent workload scaling
Telemetry processing, route planning, API handling, and historical analytics SHOULD be scaled independently when their resource profiles differ materially.

### SCAL-006 — Regional growth
Regional capacity MUST be expandable without requiring every operational request to pass through a single global synchronous coordinator.

### SCAL-007 — Bounded resource use
Services MUST define limits for concurrency, memory-intensive tasks, request sizes, and expensive planning operations.

## 4. Regional and Cell Scaling

Regional cells should isolate most regional operational state and traffic. Global coordination should be used where required for identity, governance, policy, cross-region visibility, or explicit ownership transfer.

The design must document:
- Regional ownership boundaries.
- Cell-level resource limits.
- Capacity and utilization signals.
- Cell expansion and migration procedures.
- Cross-cell routing and coordination costs.
- Recovery behavior when a cell becomes unavailable.

No global transaction is assumed across all regional cells.

## 5. Data and Event Scaling

Data partitioning must follow access patterns and ownership boundaries. Kafka partitioning must account for required ordering, consumer parallelism, and skew. PostgreSQL partitioning and sharding must be introduced based on measured data size, write rates, and query behavior rather than assumed scale alone.

Redis must remain appropriate for its assigned ephemeral or cached state. Historical data and analytical projections should not unnecessarily compete with latency-sensitive transactional paths.

## 6. Capacity Targets

Candidate future targets are:

| Dimension | Planning target | Verification status |
|---|---:|---|
| Registered drones | 10M+ | Unverified design target |
| Active drones per day | 5M | Unverified design target |
| Concurrent missions | Up to 1M | Unverified design target |
| Telemetry/event throughput | 10M+ events/sec | Unverified design target |
| API throughput | Up to 250K requests/sec | Unverified design target |
| Planning requests | Up to 25K requests/sec | Unverified design target |

These values must be refined into separate workload profiles. They do not imply that every service must process the maximum rate independently or that all targets can be achieved simultaneously.

## 7. Verification Requirements

Scalability verification must include:
- Representative load tests.
- Stress tests to identify saturation and failure behavior.
- Soak tests for sustained operation.
- Partition-skew and hot-key tests.
- Consumer-lag and recovery tests.
- Regional isolation tests.
- Cost measurements and resource utilization.
- Documented test topology and reproducible inputs.

## 8. Acceptance

A target is accepted only when the measured result, workload definition, error rate, latency distribution, resource use, and test conditions are recorded. Architectural capacity claims must be revised when benchmark evidence contradicts the model.
