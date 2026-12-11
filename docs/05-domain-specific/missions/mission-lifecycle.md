# Mission Lifecycle

## 1. Purpose

Describe the mission lifecycle from request acceptance to a verified terminal outcome.

## 2. Lifecycle States

A recommended high-level lifecycle includes:

- REQUESTED
- VALIDATING
- ACCEPTED
- PLANNING
- AWAITING_RESOURCES
- READY
- EXECUTING
- PAUSED
- REPLANNING
- RECOVERY_REQUIRED
- RECONCILIATION_REQUIRED
- COMPLETED
- PARTIALLY_COMPLETED
- FAILED
- CANCELLED
- REJECTED

Implementations may refine these states, but must define transition semantics consistently.

## 3. Intake

Validate caller identity, tenant scope, mission schema, service eligibility, requested mode, constraints, and idempotency key. Persist the request before returning a durable acceptance result.

Acceptance means the request entered the workflow; it does not mean resources are available or flight is authorized.

## 4. Planning and Readiness

Generate candidate plans, evaluate constraints, and request required resource commitments. Revalidate critical preconditions before transitioning to READY.

## 5. Execution

Execution begins only when the required approvals, resources, ownership, and safety conditions are satisfied. The orchestrator monitors command state and telemetry while preserving an auditable timeline.

## 6. Pause and Replan

Pause may result from an operator request, policy, resource degradation, or safety event. Resumption or replanning requires explicit validation of the new conditions.

## 7. Failure and Recovery

A failed service call is not necessarily a failed mission. Distinguish transient infrastructure errors, operational failures, physical failures, and unknown outcomes.

Use RECOVERY_REQUIRED when the workflow needs controlled restoration or reassignment. Use RECONCILIATION_REQUIRED when evidence conflicts or the physical outcome is uncertain.

## 8. Terminal States

Terminal states require defined completion or cancellation conditions. If later evidence requires a correction, preserve the prior terminal decision and create an audited correction or follow-up record instead of silently rewriting history.

## 9. State Transition Controls

Validate each transition against the current version, ownership epoch, actor permissions, policy, and required evidence.

## 10. Events

Representative events include `MissionRequested`, `MissionAccepted`, `MissionPlanned`, `MissionReady`, `MissionExecutionStarted`, `MissionPaused`, `MissionReplanned`, `MissionRecoveryRequired`, `MissionCompleted`, and `MissionOutcomeReconciled`.

## 11. Acceptance Criteria

- Invalid requests are rejected with stable reason codes.
- Duplicate submissions resolve to the same logical mission.
- Invalid state transitions are rejected.
- A mission cannot become READY using expired or invalid prerequisites.
- Unknown physical outcomes remain explicitly unresolved until reconciled.