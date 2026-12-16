
# Runbook: Database Failover

## Scope

Applies to PostgreSQL/PostGIS failures affecting authoritative control-plane or mission data.

## Triage

1. Identify the database cluster, region, primary, replicas, and affected schemas.
2. Check database health, replication lag, connection saturation, storage, locks, and recent changes.
3. Determine whether the primary is stopped, slow, partitioned, or potentially still accepting writes.
4. Assess data integrity and the latest trustworthy recovery point.
5. Identify services that could continue issuing writes or commands.

## Containment

- Stop or restrict affected writes when consistency cannot be guaranteed.
- Do not promote a replica until promotion conditions are verified.
- Fence the former primary from write and command-authorization paths.
- Preserve logs and replication metadata.

## Failover

1. Obtain required incident and database-owner approval.
2. Verify the candidate replica and expected data-loss boundary.
3. Fence the former primary.
4. Promote using the approved database procedure.
5. Validate schema, constraints, transaction state, and critical records.
6. Update service connections through the approved mechanism.
7. Validate idempotency, transaction boundaries, and ownership epochs.
8. Reconcile in-flight missions and commands.
9. Restore traffic gradually.

## Recovery

Rebuild derived Redis and OpenSearch projections only after authoritative records are validated. Verify event offsets and outbox publication state.

## Do Not

- Treat successful promotion as proof of zero data loss.
- allow two primaries to accept conflicting writes.
- Reset mission state to hide missing transactions.
- Replay uncertain physical commands.

## Closure

Record replication status, data-loss assessment, fencing evidence, validation results, unresolved discrepancies, and approval to resume.
