
# Runbook: Kafka Consumer Lag

## Symptoms

- Consumer lag increases over time.
- Event-derived dashboards or fleet projections become stale.
- Consumer processing latency or retry counts rise.
- Dead-letter queue volume increases.

## Triage

1. Identify affected cluster, topic, partition, consumer group, and time window.
2. Compare producer rate, consumer throughput, lag, rebalance frequency, and processing errors.
3. Check broker health, partition skew, quota throttling, and storage pressure.
4. Inspect poison events, schema failures, downstream timeouts, and retry loops.
5. Determine whether delayed events affect mission safety or only noncritical analytics.

## Containment

- Protect critical consumers from noncritical workload contention.
- Apply bounded retries and backpressure.
- Scale consumers only when partition parallelism and downstream capacity permit it.
- Quarantine invalid events through the approved DLQ path.
- Do not skip events silently when they affect authoritative projections or mission state.

## Recovery

1. Fix the identified processing or dependency failure.
2. Confirm consumer group ownership and offset behavior.
3. Resume from the approved offset or checkpoint.
4. Ensure handlers are idempotent before replaying records.
5. Monitor lag and downstream saturation as the backlog drains.
6. Validate projection versions and freshness.

## Physical Command Warning

Historical command events must not be republished to drones as a lag-remediation shortcut. Command recovery uses the command reconciliation procedure and trusted outcome evidence.

## Closure

Verify lag is stable within approved operational limits, failed records are accounted for, and derived state has been reconciled.
