
# Capacity Estimation

## 1. Purpose

This document defines the method used to estimate compute, network, storage, database, and event-processing capacity. Numerical estimates must be derived from explicit assumptions and then replaced or refined with benchmark results.

## 2. Estimation Inputs

Record these values before sizing:
- Peak and average request or event rates.
- Payload sizes and compression ratio.
- Read/write ratios.
- Workload duration and burst profile.
- Number of active entities and per-entity update frequency.
- Consumer processing time.
- Required replication and retention.
- Availability reserve and failure scenarios.
- Latency and error-rate objectives.
- Resource cost per unit of capacity.

## 3. API Throughput

For a request rate \(R\), mean service time \(L\) seconds, and desired concurrency utilization factor \(U\), a first-order estimate of in-flight work is:

\[
C \approx R \times L
\]

This is a form of Little's Law for a stable system. It estimates average in-flight work, not the number of instances required.

Instance count must be estimated from measured sustainable per-instance throughput under the actual request mix, with explicit headroom and failure reserves.

## 4. Telemetry Ingestion

For event rate \(R\) and average payload size \(S\):

\[
B_{\text{ingress}} = R \times S
\]

This is raw payload throughput in bytes per second. Actual network and storage demand will differ due to framing, compression, replication, indexes, and processing overhead.

Estimate separately:
- Ingress bandwidth.
- Broker capacity and partition count.
- Consumer processing capacity.
- Dead-letter and retry overhead.
- Historical storage growth.
- Indexing throughput.
- Replay capacity and recovery time.

## 5. Event-Processing Capacity

Measure per-consumer throughput using representative events and realistic dependencies. Estimate the number of parallel consumers from target processing rate divided by sustainable consumer throughput.

Validate that partition count, ordering constraints, and broker limits permit the intended parallelism. Increasing consumer count does not increase throughput indefinitely if a topic has insufficient partitions or a downstream database is saturated.

## 6. Database Capacity

Estimate:
- Transaction rate by entity and service.
- Query mix and query-plan cost.
- Index and table growth.
- Connection pool limits.
- Lock contention and transaction duration.
- Read-replica lag, if replicas are used.
- Backup and restore time.
- Migration impact on production traffic.

Spatial workloads must include representative geometry complexity, temporal filtering, and query selectivity.

## 7. Historical Storage

For event rate \(R\), average stored size \(S\), and retention period \(T\):

\[
V = R \times S \times T
\]

Calculate this per event category and retention tier. Include compression, replication, indexes, derived datasets, and lifecycle transitions separately.

## 8. Planning Capacity

Planning throughput depends on the search algorithm, constraint count, candidate branching, spatial data, and execution budget. Use scenario-based benchmarks rather than assuming every request has equal cost.

Measure:
- Requests accepted and completed per second.
- p50, p95, and p99 execution time.
- Timeout and rejection rate.
- CPU and memory per request.
- Candidate routes explored.
- Conflict-evaluation cost.
- Quality and validity of results.

## 9. Capacity Headroom

Capacity must be assessed under:
- Normal peak load.
- Expected bursts.
- Dependency degradation.
- Instance or node loss.
- Regional or cell failure, where continued operation is required.
- Backlog recovery after an outage.

The acceptable reserve depends on workload variability and recovery requirements. It must be recorded as an explicit assumption, not silently applied as a universal multiplier.

## 10. Estimation Record

Each estimate should include:
- Workload and measurement boundary.
- Input assumptions and units.
- Formula or benchmark method.
- Resource and instance assumptions.
- Headroom and failure reserve.
- Cost estimate.
- Sensitivity analysis.
- Validation test and measured result.
- Date and responsible reviewer.

## 11. Accuracy Statement

Estimates are directional until validated. Do not publish instance counts, cost commitments, or guaranteed throughput solely from algebraic estimates without representative measurements.
