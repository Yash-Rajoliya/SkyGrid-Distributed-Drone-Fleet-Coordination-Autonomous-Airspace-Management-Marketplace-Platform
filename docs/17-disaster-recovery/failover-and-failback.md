
# Failover and Failback

## Purpose

Define controlled transitions from a failed primary environment to a recovery environment and, when appropriate, back again.

## Failover

1. Declare the incident and establish decision authority.
2. Assess whether the primary is failed, partitioned, or untrusted.
3. Fence the former owner.
4. Select the recovery point and document expected data gaps.
5. Activate the approved recovery environment.
6. Restore authoritative data and rebuild derived state.
7. Reconcile missions, commands, reservations, and external effects.
8. Validate identity, airspace, safety, and operational readiness.
9. Enable limited traffic and expand only after successful observation.

## Failback

Failback is a new controlled migration, not an automatic reversal.

1. Confirm the original region is repaired and trustworthy.
2. Patch or rebuild it to an approved configuration.
3. Synchronize required data through a documented, domain-specific process.
4. Resolve divergence and verify current ownership.
5. Fence the active recovery owner before transferring exclusive responsibility.
6. Re-establish leases and fencing epochs.
7. Reconcile all active and uncertain operations.
8. Run readiness checks and validate command paths.
9. Transfer a limited workload cohort.
10. Monitor and complete the transition only with approval.

## Prohibited Shortcuts

- DNS changes alone as proof of ownership transfer
- Promoting a database without checking replication and divergence
- Reusing stale leases or ownership epochs
- Replaying historical command events to force state convergence
- Treating missing telemetry as proof that a mission has ended

## Completion Record

Capture the old and new owners, fencing evidence, recovery points, data reconciliation results, outstanding restrictions, validation results, approvers, and monitoring period.
