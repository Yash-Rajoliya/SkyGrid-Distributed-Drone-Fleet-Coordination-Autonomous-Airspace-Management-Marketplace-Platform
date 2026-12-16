
# Restore Procedures

## Purpose

Provide a controlled sequence for restoring data from backups or durable recovery artifacts.

## Preconditions

- An incident commander or authorized recovery lead has approved the restore.
- The target environment and data-loss boundary are identified.
- Backup provenance, integrity, and access permissions are verified.
- The target is isolated from conflicting production writers.
- Required encryption keys and compatible schema versions are available.
- Physical command issuance is restricted if mission state may be stale or incomplete.

## Procedure

1. **Declare the restore boundary.** Identify affected services, data sets, regions, and timestamps.
2. **Preserve evidence.** Protect relevant logs, audit trails, snapshots, and incident artifacts.
3. **Select a recovery point.** Document why it is suitable and what records may be absent.
4. **Provision an isolated target.** Use reviewed infrastructure definitions and approved configuration.
5. **Restore data.** Follow the store-specific documented recovery procedure.
6. **Validate integrity.** Check schema versions, constraints, object checksums, and domain invariants.
7. **Apply required log recovery.** For PostgreSQL, use the approved backup and WAL/PITR process if configured.
8. **Rebuild derived state.** Recreate Redis projections, analytics indexes, and consumer state only from validated sources.
9. **Reconcile cross-store records.** Compare mission, reservation, payment, event, and command evidence.
10. **Verify ownership fencing.** Prevent an old writer or cell from regaining control.
11. **Run readiness checks.** Validate identity, safety, airspace, fleet state, and command authorization.
12. **Obtain approval and resume gradually.** Enable only the operations cleared by the recovery lead.

## Do Not

- Restore over the only remaining copy of potentially useful evidence.
- Connect a restored database to production writers before validating ownership.
- Reset mission state to make workflows appear complete.
- Reuse expired command envelopes or old signing credentials.
- Blindly republish historical command events to physical devices.

## Completion Evidence

Record the backup identifier, recovery timestamp, data-loss boundary, integrity checks, unresolved discrepancies, ownership epoch, validation results, approvers, and any remaining restrictions.
