
# Implementation Matrix

## 1. Purpose

The implementation matrix tracks the relationship between the intended architecture, code, tests, deployment artifacts, and operational evidence.

It is a living register, not a declaration that all listed capabilities already exist.

## 2. Status definitions

| Status | Definition |
|---|---|
| `Proposed` | Defined in the target architecture but not yet scheduled or implemented |
| `Planned` | Accepted into the delivery plan |
| `In Progress` | Implementation is actively underway |
| `Implemented` | Code or configuration exists and has been reviewed |
| `Verified` | Required automated or manual verification has passed |
| `Operationally Validated` | Behavior has been validated in a representative deployed environment |
| `Blocked` | A dependency, decision, or risk prevents progress |
| `Deferred` | Explicitly postponed with a recorded rationale |
| `Not Applicable` | Not required for the agreed scope, with justification |

Do not use `Implemented` as a synonym for `Verified` or `Operationally Validated`.

## 3. Capability matrix

The initial status for the capabilities below is `Proposed` unless the implementation repository provides evidence to change it.

| ID | Capability | Primary documentation | Expected implementation evidence | Initial status |
|---|---|---|---|---|
| IM-001 | Identity and access management | `08-security-and-governance/identity-and-access-management.md` | Identity service, authorization tests, audit evidence | Proposed |
| IM-002 | Drone registration and lifecycle | `05-domain-specific/fleet-management/` | Lifecycle API, persistence, state-transition tests | Proposed |
| IM-003 | Fleet membership and health | `05-domain-specific/fleet-management/` | Fleet service, health evaluation, integration tests | Proposed |
| IM-004 | Pilot certification and assignment | `05-domain-specific/pilot-management/` | Certification records, assignment rules, authorization tests | Proposed |
| IM-005 | Airspace zones and restrictions | `05-domain-specific/airspace/` | Spatial data, restriction ingestion, validation tests | Proposed |
| IM-006 | Corridor and slot allocation | `05-domain-specific/airspace/` | Reservation logic, concurrency tests, conflict tests | Proposed |
| IM-007 | Marketplace listings and pricing | `05-domain-specific/marketplace/` | Listing and pricing APIs, policy tests | Proposed |
| IM-008 | Reservation, payment, settlement | `05-domain-specific/marketplace/` | Provider integration, reconciliation, idempotency tests | Proposed |
| IM-009 | Mission lifecycle | `05-domain-specific/missions/` | Mission state machine, persistence, transition tests | Proposed |
| IM-010 | Mission assignment | `05-domain-specific/missions/` | Assignment algorithm, lease/fencing tests | Proposed |
| IM-011 | Route planning | `05-domain-specific/route-planning/` | Planner, constraints, route-validation tests | Proposed |
| IM-012 | Conflict detection and resolution | `05-domain-specific/conflict-management/` | Conflict engine, scenario and regression tests | Proposed |
| IM-013 | Deterministic safety validation | `05-domain-specific/safety/` | Safety engine, invariant tests, failure-closed behavior | Proposed |
| IM-014 | Human takeover and resume | `05-domain-specific/operating-modes/` | Takeover workflow, priority and race-condition tests | Proposed |
| IM-015 | Fully autonomous operation | `06-ai-and-autonomy/` | Policy-gated execution, simulation, safety evidence | Proposed |
| IM-016 | Command authorization and signing | `08-security-and-governance/command-signing.md` | Signing/verifying components, key lifecycle tests | Proposed |
| IM-017 | Telemetry ingestion and processing | `03-data/telemetry-data-model.md` | Ingestion pipeline, schema validation, load tests | Proposed |
| IM-018 | Event-driven integration | `15-event-driven-architecture/` | Topic/schema definitions, outbox, consumer idempotency | Proposed |
| IM-019 | Regional cell isolation | `02-architecture/regional-architecture.md` | Deployment topology, fault-isolation tests | Proposed |
| IM-020 | Observability and SLOs | `10-observability/` | Metrics, logs, traces, dashboards, alerts | Proposed |
| IM-021 | Infrastructure and deployment | `13-infrastructure-and-deployment/` | Terraform, deployment manifests, release pipelines | Proposed |
| IM-022 | Simulation and deterministic replay | `12-testing-and-simulation/` | Scenario runner, replay fixtures, regression results | Proposed |
| IM-023 | Backup and restoration | `17-disaster-recovery/` | Backup policies, restore test records | Proposed |
| IM-024 | Operational runbooks | `18-runbooks/` | Reviewed procedures and exercise results | Proposed |

## 4. Evidence requirements

For each matrix row, record:

- Implementation repository path or pull request.
- Owning service and accountable team.
- Relevant unit, integration, contract, and end-to-end tests.
- Build and deployment evidence where applicable.
- Benchmark or simulation result for performance and safety-sensitive claims.
- Operational validation evidence for production readiness.
- Known limitations and outstanding risks.
- Date and reviewer for the latest status transition.

Evidence must be specific enough for another engineer to reproduce or inspect.

## 5. Completion rules

A capability may be marked `Verified` only when its acceptance criteria and required tests pass. Safety-critical functionality additionally requires negative-path testing, failure-mode testing, and documented safety invariants.

A capability may be marked `Operationally Validated` only after representative deployment and operational evidence exist. Passing unit tests alone is insufficient.

## 6. Change control

Update this matrix when a capability is introduced, materially changed, split, removed, or accepted into a new delivery phase. Status changes must not be made solely to make the project appear more complete.
