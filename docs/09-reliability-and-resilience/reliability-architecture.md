# Reliability Architecture

## 1. Objectives

Reliability architecture reduces the probability and impact of service failures while preserving mission correctness, regional ownership, auditability, and mandatory safety behavior.

Reliability is not a single uptime number. It includes service availability, data durability, bounded latency, recovery capability, and the ability to determine whether a physical action actually occurred.

## 2. Reliability boundaries

### Global coordination layer

Provides cross-region discovery, policy distribution, configuration, fleet-level summaries, and coordination. Global services must not become an implicit dependency for every already-authorized regional operation unless the operation requires them.

### Regional cell

Owns its assigned operational state, regional workflows, and regional service dependencies. A cell should have enough isolation that another cell's overload or failure does not exhaust its own critical resources.

### Mission and command control

Coordinates mission state transitions, resource ownership, command intent, sequence, expiry, authorization, and reconciliation. A failure in this path must not be bypassed by an optimizer or an AI agent.

### Supporting services

Includes analytics, notifications, model serving, dashboards, reporting, and noncritical enrichment. These services should be isolated from safety-critical command capacity.

## 3. Failure containment

Use:
- Separate resource pools and concurrency limits for critical and optional workloads.
- Regional and tenant-aware quotas.
- Bounded queues and consumer lag thresholds.
- Timeouts, circuit breakers, and carefully scoped retries.
- Dependency health signals and explicit degraded states.
- Bulkheads for database pools, outbound calls, and worker executors.
- Idempotent event consumers and durable workflow records.

## 4. Data correctness

PostgreSQL/PostGIS remains authoritative for configured control-plane entities. Redis may accelerate reads but must not independently establish durable ownership or authorize a mission. Kafka consumers must tolerate duplicate delivery. S3 and OpenSearch support historical and analytical use cases rather than replacing the system of record.

## 5. Recovery ordering

A typical recovery sequence is:
1. Detect and classify the failure.
2. Contain retries and stop new work where required.
3. Establish database, broker, and service health.
4. Confirm regional ownership and fencing epoch.
5. Recover durable workflow and command records.
6. Reconcile telemetry, acknowledgments, and physical state.
7. Revalidate resources, policies, and safety constraints.
8. Resume only permitted work.
9. Monitor for recurrence and record the recovery outcome.

## 6. Design constraints

- No unbounded retry loops.
- No automatic promotion based only on a stale health signal.
- No blind replay of physical commands.
- No safety-critical fail-open behavior because an optional dependency is unavailable.
- No claim of successful recovery while mission state remains indeterminate.

## 7. Acceptance criteria

Reliability mechanisms must be testable through service-level indicators, failure-injection scenarios, recovery exercises, and audit evidence. Numeric availability and recovery targets must be approved and documented per service tier rather than inferred from architecture diagrams.
