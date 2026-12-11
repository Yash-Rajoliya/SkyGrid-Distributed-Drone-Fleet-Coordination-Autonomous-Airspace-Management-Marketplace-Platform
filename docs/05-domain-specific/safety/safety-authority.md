# Safety Authority

## 1. Purpose

Safety Authority defines which actors and components may propose, evaluate, approve, commit, dispatch, or interrupt an operation.

Authority is explicit and scoped. A component's ability to calculate a candidate does not grant permission to execute it.

## 2. Roles

### Planner and optimizer
Generate candidate routes, assignments, schedules, and alternatives. They do not independently authorize flight.

### Safety engine
Evaluates mandatory constraints and returns version-bound decisions.

### Mission orchestrator
Coordinates mission state, ownership, reservations, and approved transitions.

### Authorization service
Validates actor, service, and operation permissions.

### Trusted command gateway
Enforces command-specific validation and dispatch rules.

### Human operator
May approve, take over, or intervene within granted permissions and applicable operational policy.

### Onboard flight-control and safety systems
Enforce the responsibilities assigned to them by the approved vehicle architecture.

## 3. Separation of Duties

Planning, approval, and dispatch are logically distinct responsibilities. An AI agent or optimization service must not self-approve its own proposal unless a formally approved policy explicitly grants that narrow capability and the independent mandatory gates remain intact.

## 4. Regional Authority

Each regional cell is authoritative for its assigned live operational state. Cross-region planning coordinates through explicit interfaces and handoff protocols.

A global control plane must not silently override regional restrictions or create conflicting command ownership.

## 5. Emergency Authority

Emergency permissions must be explicitly scoped by action type, trigger, target, and duration. Emergency preemption must be authenticated, integrity-protected, auditable, and compatible with applicable onboard safety protections.

## 6. Human Takeover

Takeover requires authenticated authority, explicit target and scope, command ownership coordination, and handling of outstanding commands. A takeover request alone does not prove that the vehicle is under human control.

## 7. Access Control and Audit

Use least-privilege service identities, policy-based authorization, protected signing keys, and auditable policy changes. Record who or what proposed, approved, committed, and dispatched each operation.

## 8. Verification

Test privilege escalation, stale permissions, revoked identities, cross-region ownership, emergency preemption, and unauthorized direct command paths.