# Fleet Membership

## 1. Purpose

Fleet Membership manages the relationship between a drone and an operational fleet without changing drone identity, organization ownership, or mission authority.

## 2. Membership Record

A membership record includes:
- Membership ID.
- Fleet ID and drone ID.
- Status.
- Effective start and end times.
- Created-by identity and reason.
- Aggregate version.
- Audit and correlation references.

## 3. Membership States

`PENDING`, `ACTIVE`, `SUSPENDED`, `ENDING`, and `ENDED` describe the relationship. They do not replace the drone lifecycle state.

## 4. Add and Remove Workflow

1. Authenticate the requester and authorize access to both entities.
2. Verify that the fleet and drone exist in the authoritative region or that a supported cross-region workflow is being used.
3. Validate organization and tenancy rules.
4. Check membership cardinality and policy constraints.
5. Detect conflicting active assignments where required.
6. Commit the membership change with a version check.
7. Emit the domain event and audit record.
8. Recompute dependent fleet capacity.

## 5. Cardinality

The initial product policy must explicitly define whether multiple concurrent fleet memberships are allowed. Even where multiple memberships are valid, a drone must not receive conflicting mission control authority or incompatible simultaneous assignments.

## 6. Consistency

Membership is authoritative in the owning regional database. Cached fleet views are eventually consistent and include their source version and computation time. Safety-critical mission assignment rechecks authoritative membership and eligibility.

## 7. Concurrency

Use idempotency keys for repeated add/remove requests and uniqueness constraints for the defined active membership scope. Conflicting changes must not silently create duplicate active records.

## 8. Audit and Events

Publish `fleet.membership_added`, `fleet.membership_suspended`, and `fleet.membership_ended` or a versioned equivalent. Record actor, reason, timestamps, and prior state.

## 9. Acceptance Tests

Cover duplicate additions, concurrent removal and assignment, organization mismatch, membership transfer, stale projections, and event replay.

## 10. Related Documents

- `fleet-management.md`
- `fleet-capacity.md`
- `fleet-state-machine.md`