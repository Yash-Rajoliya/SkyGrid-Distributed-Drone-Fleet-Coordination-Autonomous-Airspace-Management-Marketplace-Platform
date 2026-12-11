
# State Machine Catalog

## 1. Purpose

This catalog inventories important domain state machines and establishes conventions for state transitions. Detailed transition guards and event semantics belong in the corresponding domain documents.

State names below are proposed canonical examples. Implementations must use the domain-specific state definitions and must not assume that every entity uses the same lifecycle.

## 2. State-machine inventory

| State machine | Example states | Transition authority | Critical guards |
|---|---|---|---|
| Drone lifecycle | `PENDING_REGISTRATION`, `ACTIVE`, `SUSPENDED`, `RETIRED` | Fleet service | Identity, registration validity, administrative policy |
| Pilot certification | `PENDING`, `VALID`, `SUSPENDED`, `EXPIRED`, `REVOKED` | Pilot service | Issuer, scope, validity interval, revocation |
| Airspace reservation | `REQUESTED`, `VALIDATING`, `CONFIRMED`, `REJECTED`, `CANCELLED`, `EXPIRED` | Airspace reservation workflow | Capacity, restriction validity, concurrency |
| Marketplace reservation | `PENDING`, `CONFIRMED`, `CANCEL_PENDING`, `CANCELLED`, `EXPIRED` | Marketplace workflow | Commercial terms, payment policy, capacity commitment |
| Payment | `CREATED`, `REQUIRES_ACTION`, `AUTHORIZED`, `CAPTURED`, `FAILED`, `REFUNDED` | Payment integration/workflow | Provider result, idempotency, reconciliation |
| Mission | `DRAFT`, `VALIDATING`, `READY`, `ASSIGNED`, `EXECUTING`, `REPLANNING`, `RECOVERY`, `COMPLETED`, `ABORTED` | Mission orchestrator | Preconditions, ownership, safety, authorization, outcome evidence |
| Route plan | `PROPOSED`, `VALIDATING`, `APPROVED`, `REJECTED`, `SUPERSEDED` | Planning/mission workflow | Constraints, conflict results, safety evaluation |
| Conflict assessment | `DETECTED`, `CLASSIFIED`, `RESOLUTION_PROPOSED`, `RESOLVED`, `UNRESOLVED` | Conflict engine | Fresh state, conflict policy, valid resolution |
| Safety evaluation | `PENDING`, `PASSED`, `DENIED`, `INDETERMINATE`, `EXPIRED` | Safety engine | Applicable policy version and sufficiently fresh inputs |
| Command | `CREATED`, `VALIDATED`, `AUTHORIZED`, `SIGNED`, `SENT`, `ACKNOWLEDGED`, `OUTCOME_VERIFIED`, `FAILED`, `EXPIRED`, `CANCELLED` | Command service | Authorization, safety gate, expiry, sequence, delivery evidence |
| Operating mode | `HUMAN_CONTROLLED`, `ASSISTED`, `SEMI_AUTONOMOUS`, `SUPERVISED_AUTONOMY`, `FULLY_AUTONOMOUS`, `EMERGENCY` | Authorized mode-transition workflow | Eligibility, policy, safety, human authority, transition guards |
| Mission ownership | `UNOWNED`, `OWNED`, `TRANSFER_PENDING`, `TRANSFERRED`, `RECOVERY_REQUIRED` | Mission ownership protocol | Lease, fencing token, target readiness, reconciliation |

## 3. Transition rules

1. Only the designated authority may commit a state transition.
2. A transition must validate its source state, requested target state, actor, and guards.
3. Invalid transitions must be rejected explicitly.
4. Retried requests must not repeat irreversible side effects.
5. State changes must record correlation and causation information where applicable.
6. Concurrent updates require optimistic concurrency, version checks, or an equivalent control.
7. State changes must be recoverable after process restart.
8. Terminal states must not be reopened implicitly. Reopening requires an explicit domain rule or a new entity/version.
9. External observations and acknowledgments must be distinguished from authoritative state transitions.
10. Safety denials, emergency actions, and takeover transitions require appropriate audit evidence.

## 4. State and event distinction

A state describes the authoritative or derived status of an entity. An event describes something that happened. Event arrival order may differ from occurrence order, and a repeated event must not automatically cause a repeated state transition.

Consumers must validate event identity, schema version, entity version or sequence where available, and applicability to the current state.

## 5. Timeout and recovery behavior

Every non-terminal state that can remain active must define:
- Expected progress signal or deadline.
- Timeout behavior.
- Retry eligibility.
- Recovery or compensation path.
- Operator alert criteria.
- Reconciliation rules after restart or regional failure.

A timeout is not proof that an external operation failed. For example, a command timeout may mean its outcome is unknown; the system must reconcile before issuing a potentially duplicative physical action.

## 6. Safety and mode-transition constraints

Operating-mode transitions must be authorized and explicitly guarded. A failed autonomy service must not silently elevate or alter the declared mode. Human takeover and emergency preemption must have defined priority and must not be overwritten by delayed AI output.

## 7. Catalog maintenance

Add or revise an entry whenever a domain introduces a lifecycle or materially changes transition authority. Keep this catalog consistent with the domain state-machine documents, APIs, events, tests, and diagrams.
