# Disaster Recovery

## 1. Purpose

Disaster recovery restores platform capability after a major infrastructure, data, security, or regional incident. It includes technical recovery and validation that resumed operations remain safe.

## 2. Recovery Objectives

Each service owner defines approved RPO, RTO, dependency requirements, and recovery priority. Objectives are design commitments only after they have been tested. Record actual drill results and unresolved gaps.

## 3. Recovery Tiers

- **Tier 0 — Safety and command authority:** identity verification, policy validation, command integrity, emergency workflows, and necessary audit capability.
- **Tier 1 — Mission control:** mission ownership, lifecycle state, command sequences, and required telemetry.
- **Tier 2 — Regional operational support:** fleet discovery, airspace references, scheduling, and marketplace operations needed for eligible missions.
- **Tier 3 — Observability and analytics:** dashboards, search indexes, reports, and historical analysis, with rebuild procedures.

The final tier assignment must be approved against real dependencies; analytics or observability components may be essential to a particular recovery procedure.

## 4. Recovery Runbook

1. Declare the incident and assign an incident commander.
2. Identify affected regions, services, data, and command paths.
3. Establish a safe operating posture.
4. Select recovery points and validate integrity.
5. Restore authoritative data and configuration.
6. Rebuild derived projections and caches.
7. Re-establish ownership and fencing.
8. Reconcile physical operations and uncertain command outcomes.
9. Validate authorization, policy, and safety inputs.
10. Resume limited traffic and expand gradually.
11. Verify service-level indicators and record recovery evidence.
12. Complete a post-incident review and corrective actions.

## 5. Security Incidents

If compromise is suspected, recovery includes credential and key rotation, integrity verification, access review, and evidence preservation. Restoring a compromised snapshot without removing the cause may recreate the incident.

## 6. Drills and Evidence

Run restore tests, regional failover exercises, dependency-loss scenarios, and command reconciliation simulations. Track actual recovery time, data loss, stale-state duration, manual intervention, and failed steps.

## 7. Related Documents

- `backup-and-restore.md`
- `regional-failover.md`
- `state-reconciliation.md`
- `../03-data/data-replication.md`