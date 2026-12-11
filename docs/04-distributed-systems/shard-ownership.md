# Mission Ownership

## 1. Purpose

Mission ownership ensures that one authorized coordinator controls authoritative lifecycle transitions for a mission at a time.

## 2. Ownership Record

The mission record or associated ownership authority maintains:
- Mission ID and region.
- Current owner cell and worker identity.
- Monotonic ownership epoch.
- Lease expiry and renewal state.
- Mission aggregate version.
- Transfer or recovery status.

## 3. Acquisition

A worker may acquire a mission only if the authoritative store confirms that no current owner holds a valid lease, or a controlled transfer has fenced the prior owner. Acquisition advances the epoch atomically.

## 4. Protected Operations

Mission transitions, command sequence allocation, assignment changes, and other ownership-sensitive operations validate the current epoch. The command boundary must reject commands from stale owners.

## 5. Ownership Transfer

1. Stop new work on the source owner.
2. Record or resolve in-flight operation state.
3. Advance the ownership epoch and fence the source.
4. Assign the destination owner.
5. Reconcile mission state, command outcomes, and telemetry.
6. Resume only when required invariants are verified.

## 6. Recovery

A restarted worker must reacquire ownership and reload authoritative state. It must not resume from an in-memory snapshot without validating the current epoch.

## 7. Safety Invariant

At most one owner may commit accepted mission transitions for a given ownership epoch, and stale epochs cannot authorize physical commands. This invariant must be enforced at the durable write and command boundaries, not just in application memory.

## 8. Related Documents

- `leases.md`
- `command-sequencing.md`
- `state-reconciliation.md`
- `split-brain-prevention.md`