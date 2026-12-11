# Reservations

## 1. Purpose

Coordinate a time-bounded commercial commitment for a service while acquiring the necessary resource commitments from their authoritative owners.

## 2. Reservation Scope

A reservation may reference a quote, listing version, order, service window, customer, owning region, and required resources such as fleet capacity, a drone, a pilot, or an airspace slot.

Not every reservation requires every resource. Requirements depend on service type and operating policy.

## 3. Lifecycle

Suggested states:

- REQUESTED
- HOLDING
- CONFIRMED
- AMENDMENT_PENDING
- CANCELLATION_PENDING
- CANCELLED
- EXPIRED
- FULFILLED
- FAILED

The exact state machine must define allowed transitions and terminal states.

## 4. Temporary Holds

A hold has a unique ID, expiry, resource scope, and idempotency key. Hold expiry must be enforced by the authoritative resource owner; a delayed cleanup job alone is not sufficient.

A hold is not a permanent allocation and must not be represented as confirmed after expiry.

## 5. Reservation Workflow

1. Validate customer request and quote.
2. Resolve the owning region.
3. Request holds from authoritative resource owners.
4. Persist workflow progress and hold references.
5. Authorize payment according to policy.
6. Confirm the commercial reservation.
7. Commit required resource allocations.
8. Request mission creation.
9. Compensate or release holds if a required step fails.

Because multiple owners participate, the workflow must tolerate partial completion and duplicate messages.

## 6. Concurrency

Final capacity allocation must be atomic at the authoritative owner. Two schedulers must not both consume the same exclusive capacity merely because they read the same availability snapshot.

## 7. Expiry and Cancellation

Expiry or cancellation must trigger an idempotent release workflow. Delayed callbacks and late payment events must not revive a reservation without an explicit valid transition.

## 8. Amendments

Changes to time, scope, price, operator, or resources require a versioned amendment workflow. Revalidate affected resource commitments and disclose any commercial changes to the customer.

## 9. Flight Authorization Boundary

A confirmed reservation does not establish that the route remains safe or authorized. Mission orchestration must revalidate airspace, drone health, pilot eligibility, policy, and current operating conditions before execution.

## 10. Events and Audit

Representative events include `ReservationRequested`, `ReservationHeld`, `ReservationConfirmed`, `ReservationExpired`, and `ReservationCancelled`.

Record each state transition, actor, version, resource reference, and compensation outcome.

## 11. Acceptance Criteria

- Concurrent booking attempts cannot overbook protected capacity.
- Expired holds cannot be used to confirm a reservation.
- Partial failures produce a recoverable workflow state.
- Cancellation releases eligible resources exactly once at the logical level.
- Reservation success never bypasses mission safety validation.