# Mission Execution

## 1. Purpose

Coordinate the controlled progression of a validated mission from readiness through physical execution and verified outcome.

## 2. Preconditions

Before activation, verify:
- Current mission ownership and fencing epoch.
- Approved mission plan version.
- Eligible and healthy assigned resources.
- Valid reservations and applicable airspace constraints.
- Required pilot or supervisory authorization.
- Current operating-mode policy.
- Required safety evaluation and command authorization.
- Valid command sequence and timing constraints.

These checks are repeated at the appropriate execution boundaries because conditions may change after planning.

## 3. Execution Responsibilities

The mission orchestrator manages mission state and workflow progression. The command gateway enforces its command protocol. The drone executes accepted commands within its capabilities. Telemetry and receipts provide evidence for reconciliation.

No single acknowledgment should be treated as proof of full mission completion unless the protocol explicitly defines that meaning.

## 4. Command Pipeline

1. Derive an action from the approved plan or permitted control input.
2. Validate current mission state and ownership.
3. Apply deterministic policy and safety checks.
4. Authorize the action.
5. Create and persist the command with sequence and expiry.
6. Sign the command through the approved security boundary.
7. Dispatch through the trusted gateway.
8. Record receipt and telemetry.
9. Reconcile the observed outcome.
10. Advance mission state only when the required evidence exists.

## 5. Operating Modes

Human-controlled, assisted, semi-autonomous, supervised-autonomy, and fully autonomous modes have distinct control and supervision requirements.

Mode-specific rules determine who or what may propose actions, which approvals are required, and how takeover or emergency transitions work.

## 6. Runtime Monitoring

Monitor telemetry freshness, drone health, communication quality, mission progress, command acknowledgments, geospatial constraints, and unexpected deviations.

A safety trigger may require a pause, approved safe response, human takeover, or emergency procedure.

## 7. Partial Failure

When a command outcome is uncertain, enter a reconciliation path. Avoid issuing a conflicting action until the platform has evaluated available receipts and telemetry.

## 8. Completion

Apply mission-specific completion criteria and verify required evidence. Persist the outcome and emit a durable completion event.

## 9. Acceptance Criteria

- No command bypasses authorization and safety validation.
- Expired commands and stale ownership epochs are rejected.
- Command retries preserve logical identity.
- Execution progress can be reconstructed from durable evidence.
- Completion is based on defined evidence, not merely command dispatch.