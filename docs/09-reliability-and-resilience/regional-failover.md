# Regional Failover

## 1. Purpose

Regional failover restores eligible platform functions when a region or regional cell is unavailable, while preventing split-brain authority and unsafe mission resumption.

## 2. Preconditions

Before failover, determine:
- Whether the failure is regional, network-related, or limited to a dependency.
- Which region owns each authoritative data set and mission shard.
- Whether the original owner can still issue writes or commands.
- Whether durable records and event streams are recoverable.
- Which functions are allowed to continue during the outage.
- Whether required operational and safety context is available in the recovery region.

## 3. Ownership and fencing

Failover requires a controlled ownership transition. The new owner must acquire the valid lease and a newer fencing epoch through the authoritative mechanism. Downstream mutation paths must reject stale epochs.

Network reachability alone does not prove that the previous owner is dead. A stale regional process must not retain authority because its local health check still passes.

## 4. Recovery sequence

1. Detect and classify the regional failure.
2. Isolate or fence the prior owner where possible.
3. Confirm data recovery point and consistency.
4. Establish new ownership and fencing epoch.
5. Recover durable mission, reservation, and command records.
6. Reconcile in-flight operations using acknowledgments and telemetry.
7. Validate current airspace, resource, policy, and safety context.
8. Resume, replan, pause, cancel, or escalate each affected mission according to policy.
9. Verify service objectives and monitor for recurrence.

## 5. Physical operations

A region's loss does not mean drones stopped flying, and a recovered service does not mean drones are reachable. Maintain an explicit unknown or reconciliation-required state until evidence supports a decision.

Never replay all commands from an event log into physical devices as a recovery shortcut.

## 6. Acceptance criteria

- Failover cannot create two authoritative owners.
- Recovery respects data consistency and approved recovery objectives.
- Mission and command outcomes are reconciled.
- Failover is tested under network partitions and stale-owner scenarios.
