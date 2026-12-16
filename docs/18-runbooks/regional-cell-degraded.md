
# Runbook: Regional Cell Degraded

## Symptoms

- Regional request failures or elevated latency
- Database or Kafka degradation within one cell
- Stale fleet or airspace projections
- Repeated lease renewals or ownership errors
- Cell health diverges from global service health

## Triage

1. Identify the cell and the exact capabilities affected.
2. Determine whether the cell is overloaded, partitioned, partially failed, or unreachable.
3. Inspect database health, Kafka lag, Redis state, network paths, and deployment changes.
4. Check mission ownership epochs and lease-renewal status.
5. Determine whether commands may still be reaching devices from the affected cell.

## Containment

- Restrict new assignments to the affected cell if eligibility cannot be trusted.
- Apply approved load shedding and isolate unhealthy dependencies.
- Do not automatically transfer ownership based only on a missed heartbeat.
- Preserve command audit and mission state.
- If conflicting ownership is possible, restrict command issuance until fencing is proven.

## Recovery

1. Repair the dependency or execute the approved cell-recovery procedure.
2. Verify authoritative data integrity.
3. Establish valid ownership and fencing tokens.
4. Rebuild stale projections from authoritative data and validated events.
5. Reconcile active missions and uncertain commands.
6. Refresh airspace and weather inputs.
7. Run readiness checks and gradually restore workload.

## Escalation

Escalate to platform, database, networking, and safety owners as required. A cell partition with uncertain physical command activity is a safety-sensitive incident.

## Closure

Confirm stable service health, valid ownership, acceptable projection freshness, reconciled missions, and documented residual risks.
