# Regional Failover

## 1. Purpose

Regional failover restores eligible service responsibilities after a regional outage while preventing duplicate ownership and unsafe physical actions.

## 2. Failover Preconditions

- The failure boundary and affected services are identified.
- The destination region is approved for the data and workload.
- Required state and policy versions are available.
- The previous owner can be fenced or its authority can be safely revoked.
- Data-loss bounds are understood.
- Command and mission reconciliation is possible.
- Required safety and operational approvals are defined.

## 3. Failover Workflow

1. Detect and classify the regional incident.
2. Stop or isolate affected ingress and command paths as required.
3. Establish ownership authority and advance fencing epochs.
4. Select a recovery point within the approved RPO.
5. Restore required durable records and routing metadata.
6. Rebuild disposable projections.
7. Reconcile missions, command sequences, acknowledgements, and telemetry.
8. Validate local policy and airspace constraints.
9. Resume eligible traffic gradually.
10. Monitor errors, latency, stale state, and reconciliation backlog.

## 4. Physical Operations

A regional failover does not imply that drones stopped moving or that pending commands failed. Preserve uncertainty until supported telemetry, gateway evidence, or operator confirmation resolves it. Do not blindly replay commands from the failed region.

## 5. Cross-Region Data

Only replicate or transfer datasets permitted by residency and customer policy. Regional transfer must be explicit, versioned, auditable, and protected against simultaneous writers.

## 6. Failback

Returning to the original region is a separate controlled migration. Reconcile the active state, fence the destination owner, transfer authority, validate, and then switch routing. Do not fail back solely because the original region is reachable again.

## 7. Validation

Exercise region isolation, stale directory data, delayed replication, loss of global services, and uncertain in-flight commands in scheduled recovery drills.

## 8. Related Documents

- `disaster-recovery.md`
- `mission-ownership.md`
- `split-brain-prevention.md`
- `../03-data/backup-and-restore.md`