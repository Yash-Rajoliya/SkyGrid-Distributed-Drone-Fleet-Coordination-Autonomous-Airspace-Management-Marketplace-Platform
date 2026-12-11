
# Autonomy Requirements

## 1. Purpose

This document defines requirements for software that recommends or performs operational decisions across the platform's supported operating modes.

Autonomy is bounded by declared mode, user and system authority, applicable policy, deterministic safety validation, command authorization, and emergency controls.

## 2. Autonomy Model

The platform distinguishes:
- Human-controlled operation.
- Assisted operation.
- Semi-autonomous operation.
- Supervised autonomy.
- Fully autonomous operation.
- Emergency operating state or mode, where applicable.

The exact capabilities permitted in each mode must be defined by versioned policy and supported by the relevant drone, connectivity, and operational integrations.

## 3. Requirements

### AUT-001 — Explicit mode
Every mission or applicable controlled operation MUST have an explicit, auditable operating mode.

### AUT-002 — Eligibility
A transition to a more autonomous mode MUST validate applicable operational, resource, policy, and safety prerequisites.

### AUT-003 — Bounded authority
Autonomous components MUST operate within explicit permissions, tool scopes, resource limits, and action classes.

### AUT-004 — Independent safety gates
AI or optimization output MUST NOT independently authorize a safety-sensitive physical command.

### AUT-005 — Input freshness
Autonomous decisions MUST evaluate the freshness and validity of inputs required by the relevant policy.

### AUT-006 — Version traceability
Safety-relevant autonomous decisions SHOULD record the relevant model, policy, input, and plan versions as appropriate.

### AUT-007 — Human intervention
Supported autonomy workflows MUST define takeover, intervention, and escalation behavior.

### AUT-008 — Failure behavior
Each autonomous component MUST define behavior for model failure, timeout, invalid output, unavailable dependencies, and policy denial.

### AUT-009 — Resource bounds
Autonomous planning and execution MUST have bounded compute, time, memory, and tool-use limits appropriate to their role.

### AUT-010 — Outcome monitoring
The platform MUST monitor execution evidence and identify material divergence from the approved plan.

### AUT-011 — Replanning
A replacement plan MUST be versioned and validated before use in a context where plan validity is required.

### AUT-012 — Auditability
Material autonomous decisions and mode transitions MUST be auditable under the applicable governance policy.

## 4. Autonomy Decision Lifecycle

1. Gather authorized, sufficiently fresh inputs.
2. Generate a proposal using the permitted planner or decision component.
3. Validate schema, constraints, and permitted action class.
4. Evaluate the applicable policy.
5. Run required deterministic safety and conflict checks.
6. Confirm authority, ownership, expiry, and command preconditions.
7. Authorize and integrity-protect the command where permitted.
8. Deliver through the approved execution path.
9. Compare acknowledgment and telemetry with the expected outcome.
10. Reconcile mission state or enter a documented recovery path.

## 5. Model and Agent Governance

Where AI models or agents are used, document:
- Model and artifact identity.
- Intended use and prohibited use.
- Evaluation and regression scenarios.
- Tool permissions and data access.
- Prompt and retrieval risks where applicable.
- Output validation.
- Timeout and fallback behavior.
- Deployment and rollback process.
- Monitoring and incident response.

Model confidence alone is not sufficient proof that a physical action is safe.

## 6. Fully Autonomous Mode

Fully autonomous mode means that continuous human input is not required for every decision within the approved scope. It does not remove requirements for:
- Valid authorization and operating eligibility.
- Applicable deterministic safety controls.
- Valid route and command constraints.
- Command expiry, sequence, and integrity checks.
- Emergency handling and human intervention where supported.
- Auditability and outcome verification.

## 7. Verification

Test autonomy using repeatable scenarios that include nominal execution, invalid proposals, stale data, conflicting constraints, model timeouts, tool failures, takeover races, emergency conditions, and recovery.

## 8. Acceptance

Autonomy capability must be enabled only within the scope supported by the approved policy, integration, verification evidence, and operational procedures.
