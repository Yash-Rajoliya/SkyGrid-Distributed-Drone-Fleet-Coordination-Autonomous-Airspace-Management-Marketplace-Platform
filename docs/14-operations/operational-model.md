# Operational Model

## 1. Purpose

Define how engineering, platform operations, regional operations and safety responsibilities work together to operate the platform.

## 2. Operating Domains

- **Platform operations:** infrastructure, deployment, identity, networking and shared dependencies.
- **Service operations:** application health, incidents, release readiness and service recovery.
- **Regional operations:** regional cell health, capacity, ownership and local dependencies.
- **Fleet operations:** fleet readiness, connectivity, maintenance and resource availability.
- **Mission operations:** assignment, execution status, replanning and reconciliation.
- **Airspace operations:** restrictions, corridors, reservations and policy-relevant updates.
- **Safety and emergency coordination:** approved safety escalation and emergency procedures.

## 3. Authority Boundaries

Technical service ownership does not automatically grant authority to make operational flight decisions. Fleet, mission and airspace actions must follow the applicable authorization and safety policy.

AI systems, optimization services and automated runbooks cannot override mandatory safety controls.

## 4. Operational States

Use explicit states such as healthy, degraded, unavailable, stale, unknown, recovery required and emergency. Avoid reducing all operational health to a single green/red signal.

## 5. Control and Evidence

Operational actions that affect missions, reservations, policy, ownership or commands must produce appropriate audit records. Record actor, action, reason, target, relevant versions and outcome.

## 6. Routine Operations

Routine operations include deployment verification, capacity review, alert triage, dependency health checks, backup validation, certificate rotation, maintenance and runbook exercises.

## 7. Incident Operations

Declare incidents using approved severity criteria. Establish incident command, contain impact, preserve evidence, coordinate technical and operational teams, and verify recovery before declaring resolution.

## 8. Regional Coordination

Global coordination must respect regional ownership. During network partitions or cell failures, do not infer that a remote cell is safe to take over solely because it cannot be contacted.

## 9. Continuous Improvement

Review recurring incidents, alert quality, toil, recovery duration and runbook effectiveness. Convert lessons into tested automation, architecture changes or policy updates.