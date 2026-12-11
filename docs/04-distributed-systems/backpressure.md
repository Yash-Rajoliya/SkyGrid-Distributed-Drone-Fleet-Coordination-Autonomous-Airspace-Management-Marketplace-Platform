# Backpressure

## 1. Purpose

Backpressure prevents a producer from overwhelming a slower consumer and turning a transient slowdown into unbounded memory use, queue growth, or widespread failure.

## 2. Sources of Backpressure

- Kafka consumer lag.
- Telemetry ingestion spikes.
- Slow database or object-store sinks.
- Planning queue saturation.
- Regional network degradation.
- Expensive spatial queries.
- Downstream notification or analytics outages.

## 3. Mechanisms

- Bounded queues and buffers.
- Consumer concurrency limits.
- Broker quotas and partition-aware scaling.
- Admission control and rate limits.
- Batch size and flush thresholds.
- Producer throttling where supported.
- Priority queues with reserved safety capacity.
- Dead-letter or quarantine paths for poison records.

## 4. Safety Priorities

Protect emergency and safety-critical processing capacity from best-effort analytics, historical exports, and noncritical notifications. Backpressure must not silently discard critical events. If required command or telemetry processing cannot be maintained, transition to the defined safe degraded mode.

## 5. Queue Age

Queue age is often more operationally meaningful than queue length alone. Monitor oldest-message age, consumer lag, processing time, dropped or rejected work, and recovery rate.

## 6. Recovery

Scale consumers only when downstream capacity supports it. Increase concurrency gradually, verify ordering assumptions, and avoid aggressive rebalances that worsen lag.

## 7. Related Documents

- `load-shedding.md`
- `distributed-scheduling.md`
- `../03-data/data-partitioning.md`