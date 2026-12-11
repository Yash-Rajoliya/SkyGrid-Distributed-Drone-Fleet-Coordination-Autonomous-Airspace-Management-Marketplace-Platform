# Fleet and Drone State Machines

## 1. Purpose

This document defines the state-transition rules for fleet records and clarifies their relationship to individual drone lifecycle state.

## 2. Fleet States

Suggested fleet states:
- `DRAFT`: record created but not operationally enabled.
- `ACTIVE`: available for discovery and policy-filtered allocation.
- `SUSPENDED`: excluded from normal allocation.
- `RETIRING`: new commitments blocked while existing commitments are resolved.
- `RETIRED`: no longer available for operational allocation.

The exact allowed states should be implemented as a versioned domain contract.

## 3. Transition Rules

- `DRAFT → ACTIVE`: authorized activation after required configuration validation.
- `ACTIVE → SUSPENDED`: administrative, security, or operational restriction.
- `SUSPENDED → ACTIVE`: explicit review and authorization.
- `ACTIVE → RETIRING`: retirement begins and new allocations stop.
- `RETIRING → RETIRED`: required commitments are resolved and audit checks pass.
- `DRAFT → RETIRED`: permitted only if no operational commitments exist.

A retired fleet is not deleted merely because it is no longer active.

## 4. Invariants

- Fleet state does not override individual drone state.
- An active fleet may contain unavailable drones; capacity reflects their exclusion.
- Suspended or retiring fleets cannot accept new allocations under the default policy.
- State changes are versioned and audited.
- Concurrent state changes require expected-version checks.

## 5. Event Contract

A fleet state event includes fleet ID, prior state, new state, aggregate version, region, actor or triggering policy, reason, event ID, and occurrence time.

## 6. Related Documents

- `fleet-management.md`
- `drone-lifecycle.md`
- `fleet-membership.md`
- `fleet-capacity.md`