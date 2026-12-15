# Capacity Planning

## 1. Purpose

Capacity planning translates expected business growth and operational workload into measurable resource requirements, scaling triggers and investment decisions.

## 2. Planning Dimensions

Model capacity across:

- Registered drones, active drones and concurrently connected drones.
- Active missions and mission state transitions.
- Telemetry events per second and bytes per event.
- Kafka topics, partitions, retention and consumer groups.
- API requests per second by endpoint and tenant.
- Spatial queries per second and geometry complexity.
- Optimization jobs per second, solve duration and compute consumption.
- Database reads, writes, indexes, storage growth and connection concurrency.
- Historical retention, replay volume and analytical query load.

Registered fleet size is not equivalent to active workload. Forecast active concurrency and event rates independently.

## 3. Capacity Model

For an event workload:

`Ingest rate = active producers × average events per producer per second`

`Network bytes/second = events/second × average serialized event size`

`Daily raw bytes = events/second × average event size × 86,400`

The raw daily estimate excludes replication, indexes, compression, protocol overhead, backups and retained derived data. Include these factors separately and validate with measured storage amplification.

For service capacity:

`Required instances ≈ peak arrival rate / sustainable per-instance throughput`

This estimate is only an initial approximation. It must account for latency objectives, workload skew, dependencies, failures, autoscaling delay and safe operating headroom.

## 4. Forecast Scenarios

Maintain at least three forecasts:

- **Baseline:** expected business and operational growth.
- **High growth:** accelerated onboarding and peak activity.
- **Stress:** bursty arrivals, regional concentration, replay and partial dependency failures.

Use time-series forecasts where historical measurements exist. For new workloads, label assumptions explicitly and use scenario ranges instead of false precision.

## 5. Capacity Dimensions by Component

| Component | Primary capacity variables |
|---|---|
| API and Go services | Requests/sec, concurrency, CPU, memory, downstream latency |
| Kafka | Ingress/egress bytes/sec, partitions, replication, lag, disk |
| PostgreSQL/PostGIS | Transactions/sec, query plans, IOPS, locks, storage |
| Redis | Operations/sec, memory, key churn, network and eviction |
| Python optimization | Jobs/sec, solve time, memory, search budget |
| S3 | Object count, write/read rates, retention and retrieval |
| OpenSearch | Indexing rate, shard size, query concurrency and storage |

## 6. Headroom and Failure Capacity

Capacity plans must specify the intended operating headroom and the failures the system should tolerate. Examples include one worker unavailable, one broker degraded, or a cell operating at reduced capacity.

Do not use a universal utilization threshold for every component. Derive thresholds from observed saturation curves, latency behavior, failover requirements and scaling time.

## 7. Review Cadence

Review capacity after material changes to traffic, event schema, retention, algorithms, service topology or SLOs. Forecasts should include the assumptions, owner, measurement date, uncertainty and trigger for provisioning or architectural change.

## 8. Deliverables

Each capacity review should produce a demand forecast, bottleneck analysis, resource plan, failure-capacity assessment, cost estimate, benchmark references and risks requiring architectural work.