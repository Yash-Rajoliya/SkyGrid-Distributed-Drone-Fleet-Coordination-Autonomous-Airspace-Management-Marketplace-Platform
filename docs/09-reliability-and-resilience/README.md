# Reliability and Resilience

## Purpose

This section defines how the Drone Fleet Coordination platform detects failures, contains their impact, degrades safely, and restores service without compromising mission integrity or safety boundaries.

The platform spans global coordination services, regional cells, mission orchestration, event streaming, state stores, optimization services, and physical drones. Reliability must account for both software availability and uncertainty about the real-world state of a vehicle.

## Scope

This section covers:
- Reliability architecture and availability modeling.
- Failure-domain isolation.
- Graceful degradation and dependency failures.
- Timeout, retry, and circuit-breaker policy.
- Queue overload, backpressure, and load shedding.
- Health, readiness, and liveness.
- Regional failover and cell recovery.
- Fault injection and chaos engineering.

## Core principles

1. **Contain failures:** a component failure should not cascade across unrelated cells or tenants.
2. **Preserve safety:** loss of required safety evidence or authority must not result in implicit permission.
3. **Preserve ownership:** a recovering or failover cell must establish valid ownership and fencing before mutating authoritative state.
4. **Make uncertainty explicit:** a timeout does not prove that an operation or physical command failed.
5. **Use bounded recovery:** retries, queues, workflows, and recovery loops must have explicit budgets.
6. **Separate availability from correctness:** returning HTTP success is not proof that a mission transition or physical action completed.
7. **Prefer controlled degradation:** shed optional workloads before exhausting resources required for safety and command control.
8. **Reconcile before resuming:** mission recovery must use durable records, acknowledgments, and trusted telemetry.

## Architecture

The platform uses independently deployable services within regional cells, with explicit regional data ownership. PostgreSQL/PostGIS holds authoritative control-plane records; Redis stores ephemeral hot state; Kafka transports events; S3 retains historical data and replay artifacts; OpenSearch supports analytical queries.

The availability of one store does not automatically make another store authoritative. Cached projections and historical events must not replace current ownership or safety validation.

## Reliability outcomes

The system should distinguish:
- Available and healthy.
- Available with reduced functionality.
- Temporarily unavailable.
- Recovery in progress.
- Operational state indeterminate.
- Safety action required.
- Human intervention required.

These outcomes should be represented explicitly in service contracts, dashboards, and runbooks.

## Operational acceptance criteria

- Failure domains and critical dependencies are documented.
- Timeouts and retries have bounded, operation-specific policies.
- Overload is handled with backpressure and explicit rejection.
- Health probes distinguish process health from traffic readiness.
- Regional failover protects against stale owners and split-brain writes.
- Cell recovery reconciles mission and command state before resumption.
- Fault-injection experiments have hypotheses, abort conditions, and recorded outcomes.
