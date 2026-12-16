# Long-Running Workflows

## 1. Purpose

Long-running workflows may remain active for minutes, hours, or longer while waiting for human decisions, external providers, resource availability, environmental changes, or physical execution outcomes.

They must survive process restarts and infrastructure disruptions without depending on an in-memory call stack.

## 2. Design principles

- Persist workflow state and definition version.
- Use durable timers rather than worker sleeps.
- Represent waits as explicit states.
- Define deadlines and expiry for every external dependency.
- Correlate inbound signals with the intended workflow instance.
- Handle duplicate and out-of-order signals.
- Preserve ownership and fencing checks for mutable domain state.
- Define cancellation and recovery semantics.
- Keep workflow history within data classification and retention policies.

## 3. Wait states

Examples include:

- `WAITING_FOR_RESOURCE`
- `WAITING_FOR_APPROVAL`
- `WAITING_FOR_PROVIDER`
- `WAITING_FOR_TELEMETRY`
- `WAITING_FOR_RECONCILIATION`
- `WAITING_FOR_OPERATOR`

These are illustrative workflow states, not a universal state enumeration.

Every wait state must define the expected signal, deadline, expiry behavior, escalation path, and handling of late signals.

## 4. Timers and deadlines

Store the intended deadline durably. Timer delivery may be delayed or duplicated, so the workflow must validate current state and timer generation before acting.

A late timeout event must not override a newer successful result. Use state versioning or timer-generation identifiers to reject stale timers.

## 5. Human interaction

Human approval must identify the decision being approved, relevant object version, approver identity, authorization scope, and expiry. If the object or safety policy changes, the approval may become invalid and require renewed review.

Human approval does not replace mandatory safety checks or legal authorization.

## 6. External signals

Signals may arrive more than once or out of order. Validate correlation identifiers, source identity, expected workflow state, and version. Store accepted signals durably before progressing.

## 7. Physical execution

A workflow that waits for drone telemetry must distinguish absent data, stale data, confirmed execution, confirmed failure, and indeterminate outcome. A missing heartbeat alone does not prove that a command failed or that the drone is safe.

## 8. Cancellation

Cancellation is a business request, not proof that every downstream effect has stopped. Persist cancellation intent, inspect in-flight activities, invoke supported cancellation operations, and reconcile uncertain external effects.

For active missions, cancellation must follow the approved safety and operational procedures. Do not issue an improvised physical maneuver from a generic workflow timeout.

## 9. Recovery

On restart, reload the durable workflow definition and state, validate active ownership, recover timers, inspect incomplete activity records, and reconcile uncertain side effects before resuming.

## 10. Acceptance criteria

Test timer duplication, late signals, human approval expiry, cancellation races, long storage outages, and workflow recovery across deployment and regional failure scenarios.