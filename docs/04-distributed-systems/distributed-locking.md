# Distributed Locking

## 1. Purpose

Distributed locks coordinate mutually exclusive work across processes. They are appropriate only when the locking authority, expiry, fencing, and failure semantics are explicit.

## 2. Preferred Alternatives

Prefer database constraints, optimistic concurrency, partition ownership, or durable workflow state when they solve the problem more simply. Use a distributed lock only when mutual exclusion cannot be enforced adequately by those mechanisms.

## 3. Lock Requirements

A lock design defines:
- Resource identity and scope.
- Owner identity.
- Acquisition and release protocol.
- Expiry and renewal behavior.
- Fencing token or epoch.
- Behavior during coordinator loss.
- Idempotency of the protected operation.

## 4. Fencing

A lock holder must present a current fencing token to the protected resource. A lock that expires does not stop a paused process from resuming. Without downstream fencing, an old holder may still execute stale work.

## 5. Redis Considerations

Redis-based locks must use a documented acquisition/release protocol, unique ownership tokens, and carefully handled expiry. Redis locks must not be treated as sufficient authority for safety-critical mission or command ownership unless the complete design provides the required fencing guarantees.

## 6. Failure Handling

If ownership is uncertain, stop protected writes and reconcile. Never release another owner's lock based only on a key name or assumed timeout.

## 7. Related Documents

- `leases.md`
- `mission-ownership.md`
- `split-brain-prevention.md`