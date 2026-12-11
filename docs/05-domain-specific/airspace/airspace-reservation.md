# Airspace Reservation

## 1. Purpose

An Airspace Reservation records a mission's approved claim on a defined airspace resource and time window. It coordinates planning and allocation but is not a blanket guarantee of permission to fly.

## 2. Reservation Record

Include reservation ID, mission ID, organization, resource or slot ID, route-plan version, time window, status, expiry, policy and airspace versions, creation source, aggregate version, and audit references.

## 3. Reservation States

Suggested states:
- `REQUESTED`
- `VALIDATING`
- `CONFIRMED`
- `AMENDMENT_PENDING`
- `CANCELLATION_PENDING`
- `RELEASED`
- `EXPIRED`
- `REJECTED`
- `SUSPENDED`

Exact transitions and terminal-state behavior must be defined in the implementation contract.

## 4. Create and Confirm

1. Authenticate the requester.
2. Validate mission and organization scope.
3. Evaluate the proposed route and time window.
4. Check restrictions, capacity, and overlapping reservations.
5. Commit the reservation under concurrency control.
6. Publish the reservation event through the outbox.
7. Return the authoritative reservation ID and version.

## 5. Amendments

Changes to route, altitude, time, drone, or mission may invalidate the existing reservation. Evaluate the changed proposal before committing the amendment. Keep the old reservation state and new version auditable.

## 6. Cancellation and Expiry

Cancellation must be idempotent. Release capacity only when the authoritative transition commits. Expiry workers must use conditional state changes so a delayed expiry task cannot cancel a renewed or amended reservation.

## 7. Active Mission Changes

If a restriction or capacity change affects an active mission, mark the reservation or mission for reassessment and invoke the approved contingency workflow. Do not assume that releasing a database reservation changes the physical state of the aircraft.

## 8. Acceptance Criteria

- Reservation history is durable and auditable.
- Overlapping reservations respect configured allocation rules.
- Stale route-plan versions are rejected or reevaluated.
- Cancellation and expiry are idempotent.
- Reservation confirmation is distinct from command authorization and execution.

## 9. Related Documents

- `slot-allocation.md`
- `airspace-capacity.md`
- `dynamic-airspace.md`
- `airspace-state-machine.md`