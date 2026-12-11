# Slot Allocation

## 1. Purpose

Slot Allocation grants a bounded opportunity to use a defined airspace resource during a specified time interval, subject to current eligibility and safety constraints.

## 2. Slot Definition

A slot identifies the resource, time window, capacity unit or allocation class, policy version, status, and applicable constraints. The meaning of a slot must be explicit: a time interval alone does not necessarily represent one safe passage.

## 3. Allocation Workflow

1. Receive an idempotent request with mission and resource references.
2. Validate the caller and mission's authority to request allocation.
3. Verify the requested interval and resource version.
4. Evaluate current restrictions and capacity.
5. Check for overlapping or conflicting allocations.
6. Commit the reservation atomically.
7. Return the allocation ID, version, expiry, and conditions.
8. Revalidate before mission activation.
9. Release or amend the slot when the mission changes or ends.

## 4. Concurrency Control

Prevent double allocation using an authoritative transaction or serialized allocation service. Optimistic concurrency, exclusion constraints, or resource-scoped locking may be used where their semantics are proven. A cached availability read is not sufficient.

## 5. Expiry and Renewal

Define reservation expiry, renewal eligibility, and cleanup behavior. Expired slots must be released only according to the authoritative state and policy. A delayed cleanup event must not revive or overwrite a newer allocation.

## 6. Priority and Preemption

Any priority or preemption policy must be explicit, auditable, and jurisdiction-approved. Emergency reallocation must trigger affected-mission reassessment and must not assume that a drone can instantly stop or change route.

## 7. Acceptance Criteria

- Concurrent requests cannot claim incompatible capacity.
- Allocation results identify the policy and resource versions.
- Retries return the same logical allocation result.
- Amendments and cancellations preserve history.
- Slot ownership does not replace final route safety validation.

## 8. Related Documents

- `airspace-capacity.md`
- `airspace-reservation.md`
- `dynamic-airspace.md`
- `../../04-distributed-systems/idempotency.md`