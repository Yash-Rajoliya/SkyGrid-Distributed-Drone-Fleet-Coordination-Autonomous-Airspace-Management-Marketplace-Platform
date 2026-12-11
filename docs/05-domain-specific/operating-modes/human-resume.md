# Human Resume

## 1. Purpose

Define how an authorized human or supervisory process returns a mission from a paused, interrupted, or restricted condition to permitted operation.

Resume is distinct from takeover and must not be treated as an automatic return to the previous command stream.

## 2. Preconditions

Verify:
- The mission is in a resumable state.
- Current ownership and fencing are valid.
- The active controller and operating mode are known.
- Drone health and telemetry freshness meet policy.
- Required pilot and supervisory eligibility remains valid.
- Airspace restrictions and reservations remain valid.
- The plan and pending commands remain applicable.
- Any required safety evaluations pass.

## 3. Resume Workflow

1. Request resume with a unique operation ID.
2. Load the authoritative mission and transition state.
3. Verify operator permission and target mission.
4. Reconcile pending commands and uncertain physical outcomes.
5. Revalidate the active plan and operational constraints.
6. Obtain required approvals.
7. Commit the resume transition using the current mission version.
8. Re-enable only the actions permitted by the active mode.
9. Confirm the result and monitor initial progress.

## 4. Stale Plans and Commands

If the plan or command preconditions have expired, replan or create valid new commands. Do not replay old physical commands simply because the mission is resuming.

## 5. Failed Resume

If required evidence or prerequisites are unavailable, remain paused or restricted and return explicit reasons. Retry only when the failure is transient and the operation remains valid.

## 6. Audit

Record the requester, reason, current plan version, revalidation evidence, approvals, and resulting mission state.

## 7. Acceptance Criteria

- Resume is idempotent.
- Required safety and authorization checks are repeated.
- Stale commands cannot be revived by resume.
- The resulting control authority is unambiguous.