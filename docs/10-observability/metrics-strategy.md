# Metrics Strategy

## 1. Purpose

Metrics quantify service behavior and operational outcomes over time. They support capacity planning, SLO measurement, alerting, and trend analysis.

## 2. Metric categories

- **Traffic:** requests, events, commands, and workflows.
- **Latency:** request duration, queue delay, processing time, and workflow-stage duration.
- **Errors:** failures by stable error class and operation.
- **Saturation:** CPU, memory, connection pools, worker concurrency, queue depth, and broker lag.
- **Correctness:** duplicate suppression, rejected stale epochs, idempotency conflicts, and reconciliation outcomes.
- **Business:** accepted missions, assignment success, fulfillment, cancellation, and service delay.
- **Safety:** failed mandatory gates, stale evidence, unresolved conflicts, and safety-related escalations.
- **Recovery:** failover duration, backlog recovery, and time to reconcile affected operations.

## 3. Metric design

Every metric should have:
- A documented name and meaning.
- Unit and aggregation semantics.
- A defined owner.
- A collection method and reporting interval.
- Appropriate labels with bounded cardinality.
- A retention and alerting purpose.

Use counters for cumulative events, gauges for current state, and histograms for latency or distributions. Do not use mission IDs, drone IDs, request IDs, or arbitrary error strings as unbounded metric labels.

## 4. Cardinality and cost

Prefer bounded dimensions such as service, operation, region, result class, and deployment version. Keep detailed identifiers in logs and traces rather than metric labels.

## 5. Histogram and percentile interpretation

Use histogram buckets suitable for the latency ranges and SLO thresholds. Calculate aggregate percentiles from compatible histogram data; do not average per-instance percentile values as though they were raw observations.

## 6. Data quality

Monitor scrape failures, missing series, delayed ingestion, clock skew where relevant, and changes in instrumentation. Missing metrics must not be interpreted as zero activity or proof of health.

## 7. Acceptance criteria

Metrics have stable definitions, bounded cardinality, documented units, and owners. Dashboards and alerts use validated queries and distinguish missing telemetry from healthy behavior.
