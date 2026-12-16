# State Transition Validation

## 1. Purpose

State transition validation ensures that a requested transition is legal for the current state, object version, caller authority, and domain invariants.

Validation must occur at the authoritative state boundary. A workflow engine's local state or an event's arrival is not sufficient proof that a transition remains valid.

## 2. Validation inputs

Depending on the domain, evaluate:

- Current persisted state.
- Expected aggregate version.
- Requested transition and trigger.
- Authenticated caller or service identity.
- Authorization scope and expiry.
- Current mission ownership lease and fencing token.
- Required resource, reservation, and airspace versions.
- Safety policy version and decision freshness.
- Event source, schema, and provenance.
- Relevant deadlines and state expiry.
- Idempotency key and prior outcome.

## 3. Validation sequence

1. Authenticate the caller.
2. Authorize the requested operation.
3. Load authoritative state.
4. Verify the expected version and ownership.
5. Evaluate transition guards.
6. Check domain invariants.
7. Validate freshness and dependency versions.
8. Commit the state transition atomically.
9. Record the transition and outbox event.
10. Return the durable outcome.

The implementation may optimize reads or precompute candidates, but final validation must occur against authoritative state at the commit boundary.

## 4. Concurrency control

Use optimistic concurrency, row-level locking, compare-and-set operations, or another proven mechanism to prevent conflicting transitions. A failed compare-and-set requires a fresh read and re-evaluation, not blind repetition.

## 5. Duplicate and stale triggers

- Duplicate trigger: return the prior outcome when idempotency semantics permit.
- Stale event: reject or ignore according to the consumer contract.
- Unexpected state: route to explicit rejection or reconciliation.
- Version gap: defer, rebuild, or reconcile.
- Expired request: reject or require a new request.
- Lost ownership: stop mutation and recover under the current owner.

## 6. Safety-sensitive transitions

Transitions involving mission execution, autonomy-mode changes, human takeover, airspace restrictions, and emergency workflows require their defined safety and authorization checks.

`INDETERMINATE` is not approval. Missing, stale, contradictory, or invalid critical inputs must follow the domain's explicit conservative handling policy.

## 7. Events and atomicity

When a transition and its event are persisted in the same database boundary, use the transactional outbox pattern to prevent a committed transition from losing its event. Consumers still need idempotency because publication and delivery may be repeated.

## 8. Audit

Record the actor, requested transition, prior and resulting state, versions, decision references, timestamp, correlation ID, and rejection reason as appropriate. Sensitive payloads must follow access and retention policy.

## 9. Testing

Test illegal transitions, concurrent updates, stale versions, expired authorization, lost ownership, duplicate triggers, database failures, and crashes around the state-plus-outbox transaction.