# Mode Transition

## 1. Purpose

Define the protocol for changing a mission's operating mode while maintaining a consistent control authority and safe command progression.

## 2. Transition Triggers

A transition may result from an authorized operator request, mission-policy requirement, loss of required supervision, system degradation, or an approved emergency procedure.

## 3. Required Checks

- Current mission and mode state.
- Actor identity and permission.
- Current mission owner and fencing epoch.
- Eligibility for the target mode.
- Required pilot or supervisor availability.
- Vehicle capability and health.
- Pending command and physical-outcome status.
- Target-mode policy and operational limits.
- Required approvals and safety evaluations.

## 4. Transition Protocol

1. Persist a transition request with a unique ID.
2. Validate the requested source and target modes.
3. Acquire the appropriate mission-state version.
4. Apply the policy-specific transition checks.
5. Coordinate any required control-session handoff.
6. Resolve or constrain in-flight commands as required.
7. Commit the new mode and policy version atomically within the mission owner's boundary.
8. Notify affected control interfaces and services.
9. Record confirmation and begin target-mode monitoring.

## 5. Failed or Interrupted Transitions

Use an explicit pending or failed transition record. After a timeout, query the durable transition state instead of assuming the change failed.

If the active control authority is uncertain, restrict conflicting actions until state is reconciled.

## 6. Emergency Transitions

Emergency policy may permit a restricted transition when normal prerequisites cannot be met. Such exceptions must be predefined, narrowly scoped, audited, and incapable of bypassing the mandatory safety boundary.

## 7. Concurrency

Use mission version checks and ownership fencing. Two conflicting mode transitions must not both commit successfully.

## 8. Acceptance Criteria

- Source and target modes are validated.
- Interrupted transitions can be recovered idempotently.
- The active mode is unambiguous to all command-producing components.
- Transition completion is based on durable state, not only an acknowledgment.