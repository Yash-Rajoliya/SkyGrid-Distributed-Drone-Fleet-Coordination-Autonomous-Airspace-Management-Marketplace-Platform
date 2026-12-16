
# Regional Recovery

## Objective

Recover a regional cell while preserving its data ownership boundaries and preventing split-brain execution.

## Recovery Modes

- **In-place repair:** Restore services in the existing cell when the region remains trustworthy.
- **Cell rebuild:** Recreate the cell from reviewed infrastructure and validated data.
- **Regional replacement:** Move approved capabilities to a designated recovery region when the original region is unavailable or untrusted.

The mode is selected by the incident commander with platform, data, security, and safety owners as required.

## Procedure

1. Identify the failed cell and its mission, data, and command responsibilities.
2. Determine whether it is stopped, degraded, partitioned, or merely unreachable.
3. Establish a trustworthy fencing boundary for the old owner.
4. Restrict unsafe command paths while ownership remains uncertain.
5. Recover infrastructure and identity dependencies.
6. Restore authoritative data to the selected recovery point.
7. Re-establish leases using a new ownership epoch or fencing token.
8. Rebuild projections from authoritative state and validated event history.
9. Reconcile in-flight missions and commands.
10. Refresh airspace restrictions, weather inputs, credentials, and fleet readiness.
11. Run cell-level readiness tests.
12. Enable a limited traffic cohort and observe before expanding.

## Ownership Safety

A lease timeout alone is insufficient if an old owner can continue issuing writes or physical commands. Fencing must be enforced by the relevant downstream resource or command authorization path.

A recovered old cell must not resume control merely because it has restarted. It must prove that its ownership and configuration are current.

## Completion Criteria

- Exactly one valid owner for each exclusive mission/shard responsibility
- No stale owner can authorize conflicting commands
- Authoritative records pass integrity checks
- Ambiguous physical outcomes are reconciled or remain restricted
- Required safety dependencies are healthy and current
- Monitoring and incident escalation are active
