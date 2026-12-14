# Failure Domains

## 1. Purpose

Failure domains define the boundaries within which a fault can occur and the mechanisms that prevent it from spreading.

## 2. Failure-domain inventory

### Process and container

Examples include crashes, memory exhaustion, deadlocks, thread starvation, and container termination. Mitigations include resource limits, process supervision, health probes, and bounded concurrency.

### Node and availability zone

Examples include hardware faults, network partitions, and zone-level outages. Mitigations include spreading replicas across independent infrastructure failure domains and validating stateful recovery procedures.

### Service and dependency

Examples include database saturation, broker unavailability, DNS failures, and a slow external provider. Mitigations include timeouts, bulkheads, circuit breakers, and fallback behavior.

### Regional cell

Examples include loss of regional networking, regional database unavailability, or control-plane failure. Recovery must preserve single-writer ownership and reconcile in-flight missions.

### Cross-region control plane

Examples include global configuration outage, discovery failures, or inter-region connectivity loss. Regional operations may continue only within the approved policy and cached configuration validity window.

### Tenant and workload

Examples include a noisy tenant, expensive analytics query, runaway agent workflow, or burst of telemetry. Mitigations include quotas, admission control, workload isolation, and per-tenant fairness.

### Physical and environmental

Examples include drone communication loss, battery anomalies, severe weather, and uncertain position telemetry. These are operational hazards, not ordinary application errors. Apply the applicable safety and emergency procedures.

## 3. Failure containment

A fault in an optional model-serving service should not exhaust the command gateway's resources. A single tenant's event burst should not consume all regional broker capacity. A regional partition should not allow two owners to issue conflicting authoritative writes.

## 4. Dependencies and shared fate

Document common dependencies, shared credentials, control-plane services, DNS, certificates, network paths, and observability infrastructure. Redundant replicas that depend on the same underlying failure domain do not provide independent resilience.

## 5. Testing

Test both single-component failures and correlated failures. Validate that detection, isolation, degradation, and recovery work together.

## 6. Acceptance criteria

Each critical service documents its failure domains, isolation mechanisms, dependency graph, and recovery owner. Failure of the observability stack must not prevent the platform's independent safety controls from operating.
