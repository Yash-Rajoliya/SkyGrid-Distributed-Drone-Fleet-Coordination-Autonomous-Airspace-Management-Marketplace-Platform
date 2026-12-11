# Mission Replanning

## 1. Purpose

Create a replacement mission plan when the existing plan is no longer valid, feasible, or appropriate under current conditions.

## 2. Triggers

- Airspace restriction or corridor change.
- Weather or environmental change.
- Drone degradation or resource loss.
- Pilot or supervision availability change.
- Reservation invalidation.
- Unexpected mission progress.
- Operator request or approved policy event.
- Safety evaluation that rejects the current plan.

## 3. Replanning Boundary

Replanning generates a candidate replacement. It does not directly overwrite the active plan or automatically dispatch commands.

## 4. Workflow

1. Record the trigger and current plan version.
2. Determine whether execution must pause or enter a safe response.
3. Gather fresh resource, airspace, and policy snapshots.
4. Generate candidate alternatives.
5. Validate hard constraints and deterministic safety requirements.
6. Acquire or amend required reservations.
7. Compare the candidate against mission objectives and approved priorities.
8. Commit a new immutable plan version.
9. Reconcile in-flight commands and physical state.
10. Activate the replacement only after required authorization and validation.

## 5. AI and Optimization

AI may recommend route changes or candidate assignments. The platform must validate outputs for schema, feasibility, policy, and safety. Model confidence is not a safety guarantee.

## 6. In-Flight Commands

Commands already accepted by a device may continue to have effects. Determine their status and apply the command protocol before issuing conflicting actions.

## 7. Failure Handling

If no valid replacement exists, transition to the approved pause, recovery, cancellation, or emergency workflow. Do not keep retrying an infeasible plan indefinitely.

## 8. Auditability

Retain the old plan, new plan, trigger, input versions, validation outcomes, decision actor, and transition timestamps.

## 9. Acceptance Criteria

- The active plan is not overwritten without versioned approval.
- A replacement plan satisfies current hard constraints.
- Resource reservations are reconciled.
- In-flight physical actions are handled explicitly.
- Failed replanning leaves the mission in a defined safe workflow state.