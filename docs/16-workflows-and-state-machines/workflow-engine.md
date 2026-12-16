# Workflow Engine

## 1. Purpose

The workflow engine coordinates durable, multi-step business processes across domain services. It records progress, schedules activities, handles timeouts, and recovers execution after process or infrastructure failure.

The engine is not the authoritative owner of every domain entity. Fleet, mission, airspace, reservation, payment, and identity services remain responsible for their domain state and invariants.

## 2. Responsibilities

- Persist workflow identity, definition version, current status, and progress.
- Execute or schedule named activities.
- Record activity attempts and outcomes.
- Support durable timers and deadlines.
- Apply bounded retry policies.
- Emit workflow lifecycle events.
- Support cancellation and controlled termination.
- Recover interrupted workflows.
- Expose execution history for audit and troubleshooting.
- Enforce authorization for start, signal, cancel, resume, and administrative operations.

## 3. Workflow identity

Each workflow instance has a stable identifier and a business correlation key. Related identifiers may include `mission_id`, `reservation_id`, `payment_id`, and `correlation_id`.

Do not assume that the workflow ID is interchangeable with a mission or aggregate ID. One mission may involve multiple workflow instances for planning, assignment, execution, and reconciliation.

## 4. Workflow lifecycle

A typical engine-level lifecycle may include:

- `CREATED`
- `RUNNABLE`
- `RUNNING`
- `WAITING`
- `COMPENSATING`
- `RECOVERY_REQUIRED`
- `COMPLETED`
- `FAILED`
- `CANCELLED`
- `TIMED_OUT`

These are conceptual engine states. Domain state machines retain their own vocabulary and terminal-state rules.

## 5. Activity execution

Activities perform bounded work such as requesting a route candidate, checking resource readiness, recording a reservation, or waiting for an external provider result.

Activities should be idempotent where practical. The engine persists intent and results so that recovery can distinguish completed work from work whose outcome is uncertain.

## 6. Isolation and ownership

Workflow execution must validate the owning service's authority before mutating domain state. Mission workflows additionally validate the current mission ownership lease and fencing token.

A stale workflow worker must not continue mutating mission state after ownership has transferred. Fencing is enforced by the authoritative resource boundary, not merely by the workflow engine's local belief.

## 7. External effects

An activity that invokes a payment provider or sends a physical command has an external effect boundary. Persist an effect intent, use provider or command idempotency controls, and reconcile uncertain outcomes.

A workflow timeout or worker crash does not prove the effect did not occur.

## 8. Workflow history and observability

Record transitions, activity attempts, outcomes, retries, timeouts, signals, cancellation requests, definition versions, and correlation metadata. Redact sensitive payloads and restrict access to detailed histories.

Monitor workflow backlog, oldest runnable workflow, activity latency, timeout rate, stuck executions, recovery backlog, and compensation failures.

## 9. Engine availability

The engine must define behavior for storage outages, scheduler failure, worker crashes, broker outages, and regional cell failure. Recovery should use durable state and domain evidence rather than volatile worker memory.

## 10. Acceptance criteria

Test worker crashes, duplicate activity delivery, stale ownership, timer recovery, external-effect uncertainty, workflow-version migration, cancellation races, and restoration from durable history.