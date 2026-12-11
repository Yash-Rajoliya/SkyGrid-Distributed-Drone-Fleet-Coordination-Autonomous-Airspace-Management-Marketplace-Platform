# Mission State Machine

## 1. Purpose

Specify legal mission-state transitions and the evidence required to commit them.

## 2. State Authority

The mission owner is authoritative for mission lifecycle state. External services provide domain facts, such as drone health, pilot eligibility, reservation status, and safety evaluations, but cannot directly bypass the mission transition protocol.

## 3. Transition Requirements

Every transition must define:
- Source and destination states.
- Authorized actor or service.
- Required current version and ownership epoch.
- Preconditions and evidence.
- Side effects and emitted events.
- Timeout and retry behavior.
- Compensation or recovery path.

## 4. Representative Transitions

| From | To | Preconditions |
|---|---|---|
| REQUESTED | VALIDATING | Authenticated, schema-valid request |
| VALIDATING | ACCEPTED | Request and tenant policy valid |
| VALIDATING | REJECTED | Permanent validation or policy failure |
| ACCEPTED | PLANNING | Workflow resources available |
| PLANNING | AWAITING_RESOURCES | Plan candidate exists but resources are pending |
| PLANNING | READY | Required plan and validations approved |
| AWAITING_RESOURCES | READY | Required resources committed and revalidated |
| READY | EXECUTING | Execution boundary approves activation |
| EXECUTING | PAUSED | Approved pause or safety response |
| EXECUTING | REPLANNING | Existing plan invalidated or changed |
| EXECUTING | RECONCILIATION_REQUIRED | Outcome or state is uncertain |
| REPLANNING | READY | Replacement plan validated |
| Any eligible active state | RECOVERY_REQUIRED | Recovery workflow required |
| Active state | CANCELLED | Cancellation is safe and authorized |
| EXECUTING | COMPLETED | Completion evidence satisfied |
| EXECUTING | PARTIALLY_COMPLETED | Partial outcome verified |
| EXECUTING | FAILED | Failure criteria satisfied |

These transitions are a starting contract; the implementation must explicitly define the complete allowed-transition graph.

## 5. Concurrency

Use optimistic concurrency on mission version and fencing epoch. Concurrent requests for incompatible transitions must not both succeed.

## 6. Side Effects

Persist the state transition and outbox event in the same database transaction where feasible. Execute remote side effects through recoverable workflows rather than holding database transactions open across network calls.

## 7. Safety Overrides

Emergency handling may restrict or preempt normal execution according to approved policy. It must not create an unvalidated path to resume normal operations.

## 8. Audit

Store previous state, new state, actor, reason, mission version, policy reference, and correlation ID. Include relevant evidence references without copying unnecessary sensitive payloads.

## 9. Testing

Test every legal transition, representative illegal transitions, concurrent writes, duplicate events, process crashes, stale owners, and uncertain execution outcomes.