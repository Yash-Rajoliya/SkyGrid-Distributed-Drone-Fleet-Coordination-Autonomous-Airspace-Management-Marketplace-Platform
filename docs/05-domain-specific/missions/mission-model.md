# Mission Model

## 1. Purpose

Define the conceptual structure of a mission and its relationships with plans, assignments, commands, reservations, and outcomes.

## 2. Core Entities

### Mission

The stable aggregate representing the operational request and its lifecycle.

### MissionPlan

A versioned candidate or approved plan containing route, timing, objectives, constraints, resource requirements, and validation references.

### MissionAssignment

Associates a mission with one or more drones and, when required, pilots or other operational resources.

### MissionExecution

Tracks a specific execution attempt and its observed progress.

### Command

Represents a requested action with stable identity, target, sequence, expiry, ownership epoch, authorization references, and lifecycle state.

### MissionEvent

Records a durable domain transition or fact associated with a mission.

### SafetyEvaluation

References a deterministic safety decision, its inputs or input versions, rule version, result, and reason codes.

### MissionOutcome

Records verified completion, partial completion, failure, cancellation, or unresolved physical outcome.

## 3. Relationships

- A mission may have multiple plan versions.
- A mission may have multiple assignments over its lifetime.
- A mission may have multiple execution attempts only where the domain policy permits them.
- An execution can produce many commands and telemetry observations.
- A plan can reference reservations, airspace versions, and resource snapshots.
- A mission's state history remains auditable across reassignment and recovery.

## 4. Identifiers and Versioning

Use stable IDs for mission, plan, assignment, execution, command, and event. Maintain explicit aggregate versions for optimistic concurrency.

Do not use timestamps alone as unique identifiers or ordering guarantees.

## 5. Tenant and Regional Ownership

Every mission has an organization scope and an authoritative owning region. Cross-region movement requires an explicit transfer protocol and new ownership epoch.

## 6. Data Separation

Keep authoritative lifecycle state in the mission owner's transactional store. Store high-volume telemetry separately and reference it through stable IDs or time-bounded query keys.

Redis and search indexes are derived views, not the source of truth for mission transitions.

## 7. Integrity Constraints

- A mission cannot become executable without required validation and approvals.
- Assignments must reference eligible resources.
- Plan versions are immutable once accepted for execution, except through explicit amendment or replacement.
- Command sequences are unique within their defined target scope.
- State transitions must satisfy the mission state machine.
- Completion must satisfy configured evidence requirements.

## 8. Extensibility

Mission categories may define additional typed attributes and completion criteria. Avoid unrestricted arbitrary fields for safety-relevant constraints.

Schema evolution must preserve compatibility, validation, audit, and replay semantics.