# Drone Lifecycle

## 1. Purpose

The drone lifecycle defines permitted transitions from initial registration through verification, operational readiness, suspension, maintenance, retirement, and decommissioning.

## 2. Lifecycle States

| State | Meaning |
|---|---|
| `PENDING_REGISTRATION` | Registration request accepted for validation |
| `REGISTERED` | Authoritative record created; not yet operationally eligible |
| `VERIFYING` | Identity, ownership, device, and required metadata checks are in progress |
| `READY` | Required verification passed; may be considered for assignment |
| `ACTIVE` | Participating in an authorized operational workflow |
| `DEGRADED` | Operating status or capability is reduced; policy determines eligibility |
| `SUSPENDED` | Administrative or security control blocks normal operations |
| `MAINTENANCE` | Unavailable for normal assignment while maintenance is in progress |
| `QUARANTINED` | Suspected compromise, integrity issue, or unresolved safety concern |
| `RETIRING` | New assignments are blocked while existing obligations are resolved |
| `DECOMMISSIONED` | Operational use permanently disabled |

`ACTIVE` is a platform lifecycle state, not proof that the aircraft is airborne or physically executing a mission. Flight state is derived from the mission and telemetry domains.

## 3. Transition Rules

- Registration creates `PENDING_REGISTRATION` or `REGISTERED` according to the API contract.
- Verification must succeed before transition to `READY`.
- Activation requires current eligibility and a valid operational assignment.
- A fault may cause `DEGRADED`, `SUSPENDED`, or `QUARANTINED`, depending on severity and policy.
- Maintenance requires removal from incompatible assignments.
- Retirement blocks new assignments and requires existing missions to be safely completed, transferred, or aborted.
- Decommissioning requires authorization and retention of required audit evidence.
- Re-entry from quarantine or suspension requires explicit verification and an authorized transition.

## 4. Safety Invariants

- A decommissioned drone cannot be assigned to a new mission.
- A quarantined or suspended drone is excluded from normal eligibility.
- A lifecycle update cannot erase unresolved command outcomes.
- Administrative state cannot override fresh safety-critical device faults.
- A status update alone cannot authorize a physical command.

## 5. Concurrency and Versioning

Lifecycle mutations use optimistic concurrency or equivalent conditional writes. Each accepted transition increments the aggregate version and emits a durable event. Concurrent transitions that conflict with the expected version are rejected and retried only after re-reading authoritative state.

## 6. Recovery

After service restart or regional failover, reload authoritative lifecycle state and reconcile it with current telemetry, mission assignments, and outstanding maintenance or security records. Do not reconstruct authoritative state from a cache alone.

## 7. Acceptance Tests

Test invalid transitions, concurrent maintenance and assignment, quarantine during an active mission, decommissioning with outstanding obligations, duplicate requests, and delayed events.

## 8. Related Documents

- `fleet-state-machine.md`
- `drone-identity.md`
- `fleet-health.md`
- `fleet-capacity.md`