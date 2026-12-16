# Workflow Orchestration

## 1. Purpose

Workflow orchestration coordinates a business process through explicit steps, dependencies, decision points, and recovery paths.

The orchestrator owns process progression; domain services own their respective authoritative records and enforce their own invariants.

## 2. Orchestration model

A typical workflow contains:

1. Trigger validation.
2. Durable workflow creation.
3. Input and ownership validation.
4. Resource or policy checks.
5. Calls to domain activities.
6. Waits for events or external outcomes.
7. State transition validation.
8. Completion, cancellation, compensation, or reconciliation.
9. Audit and outcome publication.

Each activity has an explicit contract: inputs, outputs, idempotency behavior, timeout, retry policy, side effects, and error classification.

## 3. Orchestration versus choreography

Use orchestration when a process requires a visible owner, explicit ordering, deadlines, compensation, or a clear recovery procedure. Choreography is suitable for simpler event reactions where no single coordinator must manage the entire process.

Avoid hiding critical mission progression across an undocumented chain of event handlers. Safety-sensitive and long-running workflows should have a discoverable state and accountable owner.

## 4. Mission workflow example

A mission orchestration workflow may:

- Validate the mission request.
- Resolve the relevant regional cell.
- Validate pilot and drone eligibility.
- Evaluate airspace and resource constraints.
- Request candidate route plans.
- Validate candidate plans through deterministic safety gates.
- Commit assignment and mission version changes.
- Await execution readiness.
- Coordinate authorized command requests.
- Observe telemetry and command receipts.
- Reconcile ambiguous outcomes.
- Complete, replan, recover, or escalate.

A route candidate or optimization result is not an authorization to execute.

## 5. Durable checkpoints

Persist progress before crossing critical side-effect boundaries. Store activity inputs and outputs according to classification and retention policy. Large or sensitive payloads may be stored as restricted references rather than duplicated in workflow history.

## 6. Concurrency

Workflows must handle duplicate triggers, concurrent signals, timer races, and cancellation requests. Use idempotency keys, compare-and-set state transitions, aggregate versions, and ownership fencing where appropriate.

## 7. Error handling

Classify errors as retryable, permanent, policy-rejected, expired, or uncertain. A timeout from an external dependency may indicate an unknown result, not failure. Route uncertain operations into reconciliation.

## 8. Cross-region execution

A workflow that operates on regional mission state must respect regional ownership. Cross-region orchestration may coordinate high-level requests, but it cannot mutate regional authoritative state without the defined ownership and authorization protocol.

## 9. Observability

Every workflow should expose current state, age, last successful step, pending activity, retry count, and recovery status, subject to access controls. Use correlation IDs and trace context for cross-service investigation.

## 10. Acceptance criteria

The implementation must demonstrate deterministic progression under duplicate triggers, activity retries, worker restarts, delayed events, external timeouts, cancellation races, and regional ownership changes.