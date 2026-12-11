# Fully Autonomous Mode

## 1. Purpose

Fully autonomous mode allows an eligible mission to execute without continuous human input for ordinary in-scope decisions, within explicitly approved limits.

“Fully autonomous” does not mean unrestricted autonomy, absence of oversight obligations, or permission to bypass deterministic safety enforcement.

## 2. Eligibility

Before activation, verify:
- Mission category and jurisdiction permit the mode.
- The drone and required systems support the approved capability.
- The operator and organization satisfy applicable requirements.
- Mission plan and operating envelope are approved.
- Required resources and reservations are valid.
- The policy defines communications-loss and degraded-operation behavior.
- Required fallback and emergency capabilities are available.
- The deterministic safety checks pass.

## 3. Authority Boundary

The autonomy system may select actions only within its granted scope. It cannot change its own authorization, expand its operating envelope, disable safety rules, or promote itself to a more permissive mode.

AI-generated decisions remain subject to schema validation, policy evaluation, authorization, and deterministic safety checks.

## 4. Execution

1. Commit an approved plan and mode configuration.
2. Verify current ownership and execution preconditions.
3. Activate through the trusted command path.
4. Evaluate permitted actions using current inputs.
5. Validate each command under applicable policy and safety constraints.
6. Monitor execution and physical outcomes.
7. Enter a restricted or emergency path when required.
8. Reconcile mission completion using required evidence.

## 5. Degraded Operation

Stale telemetry, unexpected environment, resource degradation, or loss of required services must trigger the configured response. The system must not continue on an unbounded assumption that previously valid conditions remain valid.

## 6. Human Intervention

An authorized human takeover or emergency action may supersede normal autonomous decision-making according to the approved control protocol. The transition must preserve fencing, command ordering, and physical-state reconciliation.

## 7. Fail-Safe Design

Define and test the response to communication loss, sensor faults, navigation uncertainty, command ambiguity, and loss of required services. The correct fallback depends on vehicle capability and operating context; no single fallback is universally safe.

## 8. Auditability

Record the active policy version, autonomy mode, plan version, decision evidence, commands, safety decisions, and intervention events required for reconstruction.

## 9. Acceptance Criteria

- Autonomy cannot self-authorize additional privileges.
- Every command passes the required safety and authorization boundary.
- Required fallback behavior is defined and tested.
- Unknown physical outcomes are reconciled.
- Mode eligibility and activation are auditable.