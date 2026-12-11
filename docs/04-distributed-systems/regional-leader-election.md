# Regional Leader Election

## 1. Purpose

Regional leader election selects a coordinator for duties that require a single active leader, such as partition assignment or regional scheduling coordination. It must not create an unbounded global dependency for all regional operations.

## 2. Design Requirements

- Use a well-defined consensus-backed or otherwise authoritative election mechanism.
- Assign a monotonically increasing term or fencing epoch.
- Require current-term validation for protected writes.
- Define startup, renewal, expiry, and resignation behavior.
- Separate leader duties from per-mission ownership where possible.
- Ensure followers can perform safe read-only or independent work.

## 3. Leadership Is Not Physical Authority

A regional leader cannot bypass command authorization, safety validation, command sequence checks, or emergency preemption. Leader election coordinates service responsibility; it does not prove a drone is in a particular physical state.

## 4. Failure Handling

When the leader becomes unreachable, followers must not all assume leadership. Wait for the authoritative election mechanism and fencing transition. During quorum loss, stop actions that require a new leadership decision and continue only explicitly safe local behavior.

## 5. Operational Considerations

Monitor leader term changes, election frequency, lease renewal failures, quorum health, and time spent without a leader. Repeated elections may indicate overload or network instability.

## 6. Related Documents

- `leases.md`
- `shard-ownership.md`
- `split-brain-prevention.md`
- `regional-failover.md`