
# Workload Model

## 1. Purpose

This document defines the workload categories used for capacity planning, performance testing, and operational design.

A workload profile must describe not only its peak rate, but also its request mix, payload size, concurrency, geographic distribution, and failure behavior.

## 2. Workload Categories

| Workload ID | Category | Representative operations | Primary pressure |
|---|---|---|---|
| WL-001 | Identity and administration | Login integration, authorization, configuration | Authentication dependencies and policy evaluation |
| WL-002 | Fleet management | Registration, capability updates, health queries | Transactional writes and entity lookups |
| WL-003 | Pilot management | Certification queries, eligibility checks, availability | Read consistency and eligibility validation |
| WL-004 | Airspace | Spatial queries, restriction updates, reservations | Spatial query cost and concurrent allocation |
| WL-005 | Marketplace | Listings, quotes, reservations, payment reconciliation | Mixed reads/writes and external-provider latency |
| WL-006 | Mission orchestration | Creation, assignment, transitions, reconciliation | Transaction contention and cross-service coordination |
| WL-007 | Route planning | Candidate generation and route validation | CPU, memory, search complexity |
| WL-008 | Conflict evaluation | Spatial-temporal overlap and resolution candidates | Spatial indexing and candidate volume |
| WL-009 | Command control | Validation, signing, delivery tracking | Latency, integrity, ordering, and availability |
| WL-010 | Telemetry ingestion | Device observations and status messages | Network throughput and broker capacity |
| WL-011 | Telemetry processing | Enrichment, aggregation, anomaly detection | Consumer throughput and downstream writes |
| WL-012 | Historical storage | Archival, replay, retention | Storage bandwidth and lifecycle operations |
| WL-013 | Search and analytics | Dashboards, queries, historical exploration | Indexing, query cost, and projection lag |
| WL-014 | Operations and audit | Logs, metrics, traces, audit events | Ingestion volume, retention, and searchability |

## 3. Required Workload Parameters

Every performance profile must specify:

- Average and peak arrival rate.
- Arrival distribution and burst duration.
- Request type mix.
- Payload size distribution.
- Read/write ratio.
- Entity and tenant distribution.
- Concurrency and in-flight request limits.
- Dependency latency assumptions.
- Expected retry and duplicate rate.
- Data volume and retention period.
- Target latency percentiles.
- Allowed error and rejection rates.
- Regional and cell distribution.

## 4. Traffic Shapes

Use more than one traffic pattern:
- **Steady state:** sustained representative demand.
- **Burst:** short, elevated arrival rates.
- **Ramp:** gradually increasing load.
- **Skewed:** uneven distribution across tenants, fleets, missions, or partitions.
- **Recovery:** backlog replay after a dependency outage.
- **Degraded dependency:** partial failure with retries and timeouts.
- **Soak:** sustained load long enough to reveal leaks, resource drift, and growing queues.

## 5. Workload Separation

Control-plane administration, safety-sensitive command handling, telemetry ingestion, planning, and analytics have different latency and resource needs. Benchmarks must identify these differences rather than using a single aggregate request rate as the only acceptance criterion.

Analytics and background reprocessing should not be allowed to consume unbounded resources required by critical control workflows.

## 6. Event Workload

For each event family, define:
- Producer count and event rate.
- Payload size distribution.
- Partition key and ordering requirements.
- Retention and replay horizon.
- Consumer count and sustainable processing rate.
- Duplicate and out-of-order handling.
- Expected consumer lag.
- Dead-letter and recovery policy.

## 7. Regional Workload

Record demand per region and cell, including peak skew and cross-region coordination. A global average can conceal regional hot spots and fail to reveal whether a cell can sustain required traffic after another cell becomes unavailable.

## 8. Baseline and Change Control

Version workload profiles and store the exact inputs used by load tests. Changes to payloads, request mixes, retention, concurrency, or region distribution can invalidate previous benchmark comparisons.

## 9. Acceptance

A performance result is comparable only when the tested workload profile, environment, software revision, and measurement boundaries are known.
