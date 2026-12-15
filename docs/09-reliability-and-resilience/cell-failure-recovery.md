# Cell Failure Recovery

## 1. Purpose

Cell failure recovery restores a regional operational cell after service, infrastructure, or state-store failure.

A cell is a logical isolation and ownership boundary, not simply a Kubernetes namespace.

## 2. Failure classification

Classify failures as:
- Individual service failure.
- Worker or node failure.
- Availability-zone impairment.
- Regional network partition.
- Database or broker failure.
- Cell-wide control-plane outage.
- Corrupted or inconsistent durable state.
- Suspected compromise requiring isolation.

## 3. Recovery procedure

### Phase A — Contain

Stop retry storms, limit new work, protect surviving dependencies, and isolate compromised components. Publish an explicit cell status.

### Phase B — Establish infrastructure

Restore network, compute, credentials, certificates, databases, and broker connectivity. Verify configuration and schema compatibility.

### Phase C — Establish authority

Confirm the active cell identity, ownership leases, fencing epochs, and authoritative write paths. Do not promote a replacement based only on container or node health.

### Phase D — Restore durable state

Recover database records, broker offsets, durable workflow records, and required configuration. Rebuild disposable Redis projections and analytical indexes from authoritative sources where applicable.

### Phase E — Reconcile operations

Compare intended actions with command records, device acknowledgments, and trusted telemetry. Mark unresolved outcomes as indeterminate and route them to the appropriate recovery workflow.

### Phase F — Resume selectively

Revalidate resources, airspace, route versions, policies, approvals, and safety evidence. Resume only work that satisfies the current conditions.

## 4. Recovery validation

Verify data consistency, consumer lag, queue age, stale ownership rejection, mission reconciliation backlog, and critical control-path readiness. Keep the cell restricted if any mandatory check remains unresolved.

## 5. Acceptance criteria

- Recovery steps are automated where safe and documented where manual.
- Durable state is restored before dependent workflows resume.
- Ownership fencing is verified.
- Unknown physical outcomes are preserved and investigated.
- Recovery completion is recorded with evidence.
