# Capacity Operations

## 1. Purpose

Operationalize capacity forecasts, saturation monitoring, scaling decisions and overload recovery.

## 2. Signals

Monitor API latency and errors, request concurrency, queue depth, Kafka lag, database saturation, Redis memory, worker utilization, optimizer backlog, telemetry freshness and regional capacity.

## 3. Routine Review

Compare observed demand with the approved capacity model. Review trends, peak-to-average ratios, tenant skew, storage growth, service quotas and the ability to tolerate planned failure scenarios.

## 4. Scaling Actions

Possible actions include adding replicas, increasing worker capacity, adjusting partitions, provisioning data-store resources, shifting eligible workloads and deferring noncritical jobs.

Before scaling, verify that downstream dependencies can accept the additional load.

## 5. Overload Response

Use bounded queues, admission control, rate limits and approved load-shedding policies. Preserve critical safety checks and required command/audit evidence. Mark stale or unknown state honestly.

## 6. Regional Capacity

Track demand and headroom per cell. Global aggregate capacity can conceal a saturated region. Workload relocation requires valid data ownership and a supported migration or failover procedure.

## 7. Recovery

Increase capacity gradually and drain backlogs at a controlled rate. Observe downstream saturation and duplicate processing. Do not replay physical commands to recover a processing backlog.

## 8. Cost

Review resource utilization, idle capacity, scaling efficiency and storage/egress cost alongside reliability and performance. Cost optimization must not violate required safety or recovery headroom.

## 9. Capacity Incident

Document the saturation point, affected workloads, mitigation, recovery behavior and forecast changes. Feed findings back into performance tests and capacity planning.