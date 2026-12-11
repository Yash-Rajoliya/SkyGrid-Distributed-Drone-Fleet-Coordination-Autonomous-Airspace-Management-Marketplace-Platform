# Conflict State Machine

## 1. Purpose

The Conflict State Machine tracks the lifecycle of a detected incompatibility from initial assessment through classification, resolution, verification, and closure.

## 2. States

- `DETECTED`: a potential conflict has been identified.
- `CLASSIFYING`: evidence and applicable rules are being evaluated.
- `CONFIRMED`: the assessment identifies a conflict requiring handling.
- `INDETERMINATE`: available data cannot establish a reliable result.
- `RESOLUTION_PENDING`: a resolution workflow has been created.
- `MITIGATION_PROPOSED`: a candidate response exists.
- `MITIGATION_VALIDATING`: safety and authority checks are in progress.
- `MITIGATION_COMMITTED`: the authorized change has been committed.
- `VERIFYING`: execution or resulting state is being checked.
- `MITIGATED`: evidence confirms the defined mitigation condition.
- `ESCALATED`: human or emergency handling is required.
- `CLOSED`: the conflict has an authorized final disposition.

## 3. Transitions

- `DETECTED → CLASSIFYING` after initial validation.
- `CLASSIFYING → CONFIRMED` when the policy-defined conflict condition is established.
- `CLASSIFYING → INDETERMINATE` when evidence is insufficient.
- `CONFIRMED → RESOLUTION_PENDING` when a resolution workflow is initiated.
- `RESOLUTION_PENDING → MITIGATION_PROPOSED` when a candidate is available.
- `MITIGATION_PROPOSED → MITIGATION_VALIDATING` before commit.
- `MITIGATION_VALIDATING → MITIGATION_COMMITTED` only after required checks and authorization succeed.
- `MITIGATION_COMMITTED → VERIFYING` when execution or state change begins.
- `VERIFYING → MITIGATED` only when required evidence confirms mitigation.
- Any applicable state may transition to `ESCALATED` when policy requires intervention.
- `INDETERMINATE` may be reassessed when reliable new evidence arrives.
- `MITIGATED → CLOSED` requires the configured closure conditions.

## 4. Invariants

- A proposed mitigation is not a committed action.
- A committed action is not proof of physical execution.
- An unconfirmed outcome must not be labeled mitigated.
- New evidence may reopen or supersede a prior assessment.
- State transitions retain assessment, route, mission, and policy versions.
- Safety rules remain authoritative regardless of conflict priority.

## 5. Persistence and Concurrency

Persist state transitions and assessment references. Use optimistic concurrency or an equivalent mechanism to prevent multiple workers from committing incompatible mitigations.

## 6. Recovery

After service restart or regional failover, reload durable conflict state and reconcile it with current trajectories, reservations, commands, and telemetry.

## 7. Testing

Test duplicate detections, conflicting assessments, concurrent mitigations, failed dispatch, unknown physical outcomes, reopened conflicts, and regional recovery.