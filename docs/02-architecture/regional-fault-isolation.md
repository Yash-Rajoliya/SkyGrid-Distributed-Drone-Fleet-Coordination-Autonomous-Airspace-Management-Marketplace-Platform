
# Regional Fault Isolation

## 1. Purpose

This document defines how regional cells should limit the spread of failures and recover without creating conflicting authority over missions or operational state.

Fault isolation is a property that must be demonstrated by the deployed topology and failure tests.

## 2. Failure Domains

Consider these failure domains separately:
- Process or container.
- Kubernetes node.
- Availability zone.
- Regional cluster or cell.
- Regional database or broker.
- Global coordination service.
- External provider.
- Network partition.
- Shared identity, policy, or observability infrastructure.

Different failures require different mitigation and recovery behavior.

## 3. Requirements

### RFI-001 — Dependency containment
A regional service MUST use bounded timeouts and concurrency limits for remote dependencies.

### RFI-002 — Regional autonomy within policy
A cell SHOULD continue eligible local operations during an unrelated global outage when its required local state, authorization, and valid policy remain available.

### RFI-003 — No unsafe fail-open
Required safety or authorization failure MUST NOT be converted into permission to execute a protected action.

### RFI-004 — Ownership fencing
Regional recovery MUST prevent stale mission owners from committing authoritative updates.

### RFI-005 — Recovery reconciliation
A replacement owner MUST reconcile mission state and uncertain physical outcomes before resuming affected execution.

### RFI-006 — Isolation evidence
Regional fault-containment claims MUST be supported by tests or operational exercises.

## 4. Isolation Mechanisms

Potential mechanisms include:
- Regional routing and local service discovery.
- Cell-specific resource limits and admission control.
- Independent data ownership.
- Bounded cross-region dependencies.
- Circuit breakers and load shedding.
- Regional event-processing capacity.
- Separate deployment and rollout controls.
- Explicit policy freshness and local validity rules.

No single mechanism guarantees full isolation when shared infrastructure remains a common dependency.

## 5. Regional Failure Procedure

1. Detect the failure and identify its scope.
2. Prevent cascading retries and uncontrolled load.
3. Preserve local state and audit evidence where possible.
4. Determine whether current ownership remains valid.
5. Restrict operations that require unavailable or stale information.
6. Restore dependencies or initiate approved recovery.
7. Transfer ownership only through the defined protocol.
8. Reconcile commands, telemetry, events, and mission state.
9. Validate service health and safety preconditions.
10. Record recovery evidence and remaining limitations.

## 6. Common-Mode Failures

The architecture must identify shared components whose failure could affect multiple regions, such as identity providers, global policy distribution, signing-key infrastructure, shared DNS, or common deployment pipelines.

Mitigations may include local caching within validity limits, controlled redundancy, independent recovery paths, and tested degraded modes. These must not weaken security or safety requirements.

## 7. Verification Scenarios

- Global control-plane outage.
- One regional database unavailable.
- Kafka consumer lag or broker outage.
- Cell resource exhaustion.
- Regional network partition.
- Stale ownership lease.
- Partial policy propagation.
- Delayed command acknowledgment during recovery.
- Replacement cell startup with stale cached state.

## 8. Acceptance

Fault isolation is accepted only for the tested failure scenarios and stated operating conditions. Do not claim that a region is independent if it relies on an unmitigated shared dependency.
