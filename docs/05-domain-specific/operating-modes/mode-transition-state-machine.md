# Mode Transition State Machine

## 1. Purpose

Specify the lifecycle of a request to change operating mode.

## 2. Transition States

Suggested states:
- REQUESTED
- VALIDATING
- PREPARING
- AWAITING_APPROVAL
- HANDOFF_PENDING
- COMMITTING
- COMPLETED
- REJECTED
- FAILED
- RECONCILIATION_REQUIRED

The transition workflow state is separate from the mission's active operating mode.

## 3. Transition Preconditions

Before preparation, verify actor authorization, current mission version, source mode, target-mode eligibility, ownership epoch, and required policy.

## 4. Preparation

Preparation may include notifying the current controller, confirming supervisor availability, checking target-mode prerequisites, and handling pending commands. Preparation must not silently activate the target mode.

## 5. Commit

Commit the active mode, policy version, and transition record through the authoritative mission-state boundary. Concurrent or stale transitions are rejected.

## 6. Failure Handling

A failed transition leaves the system in the last verified mode unless a separately defined emergency policy dictates a restricted state. If the actual control state cannot be established, enter reconciliation rather than guessing.

## 7. Audit

Record request ID, source mode, target mode, actor, policy version, decision, failure reason, and transition timestamps.

## 8. Testing

Test duplicate requests, concurrent transitions, expired authorization, supervisor loss, owner failover, delayed acknowledgments, and process crashes between preparation and commit.