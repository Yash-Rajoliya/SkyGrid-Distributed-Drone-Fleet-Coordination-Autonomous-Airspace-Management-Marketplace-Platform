
# Phase Plan

## 1. Phase model

Phases define the intended order of implementation and the evidence required to advance. They are not calendar commitments.

A phase may be declared complete only when its exit criteria are met and outstanding risks are recorded.

## 2. Phases

| Phase | Name | Primary deliverables | Exit criteria |
|---|---|---|---|
| P0 | Engineering foundation | Repository conventions, CI, documentation baseline, ADR process | Reproducible build/test path and reviewed contribution controls |
| P1 | Identity and platform foundation | Authentication, authorization, configuration, audit foundation | Protected operations and security failure paths verified |
| P2 | Fleet and pilot management | Drone registry, fleet membership, pilot eligibility | Lifecycle and assignment rules tested |
| P3 | Airspace foundation | Spatial model, zones, corridors, restrictions, reservations | Spatial, temporal, and concurrent reservation cases verified |
| P4 | Mission orchestration | Mission state machine, ownership, leases, reconciliation | Restart and stale-owner scenarios verified |
| P5 | Planning and safety | Route planning, conflict detection, safety gates, command integrity | Invalid, stale, unauthorized, and unsafe commands rejected |
| P6 | Telemetry and events | Ingestion, schemas, consumers, replay, historical storage | Overload, duplicate delivery, and replay behavior tested |
| P7 | Marketplace | Listings, pricing, reservation, payment, settlement | Idempotency and cross-service recovery verified |
| P8 | Operating modes and autonomy | Mode transitions, takeover, autonomous policy execution | Simulation and safety regression gates passed |
| P9 | Production hardening | SLOs, security validation, backup/restore, runbooks | Readiness review and recovery exercise passed |
| P10 | Regional expansion | Regional cells, handoff, capacity and isolation validation | Regional failure and recovery evidence accepted |

## 3. Cross-phase requirements

Every phase must include:
- Defined scope and explicit non-goals.
- Service and data ownership.
- API and event contract changes.
- Security and privacy impact review.
- Observability requirements.
- Automated tests appropriate to risk.
- Migration and rollback planning where relevant.
- Documentation and traceability updates.

## 4. Safety-specific advancement rules

Any phase affecting route execution, command generation, operating modes, or flight behavior must include safety review and negative-path testing. Autonomous operation must not advance to physical operational trials solely on the basis of model accuracy or successful nominal-path simulations.

Human takeover, emergency preemption, stale command rejection, loss of connectivity, and invalid telemetry must be tested explicitly.

## 5. Parallel execution

Phases may overlap when interfaces are stable and dependencies are understood. Parallel teams must use agreed contracts and must not independently redefine shared entity identifiers, state transitions, or event semantics.

## 6. Phase acceptance record

For each phase, record:

- Phase identifier and accountable owner.
- Scope completed and scope deferred.
- Requirement IDs satisfied.
- Pull requests and release identifiers.
- Test and simulation results.
- Performance and recovery evidence, where applicable.
- Security and safety review outcomes.
- Known issues and residual risks.
- Approval date and approving roles.

## 7. Replanning

If an exit criterion cannot be met, the phase remains incomplete or receives an explicitly approved exception with compensating controls. Do not silently weaken acceptance criteria to preserve the original schedule.
