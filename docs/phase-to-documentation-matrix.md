
# Phase-to-Documentation Matrix

## Purpose

This matrix identifies the primary documentation that should guide implementation and be updated during each delivery phase. It is a planning aid; the requirements and architecture traceability matrices provide finer-grained traceability.

| Phase | Primary documentation areas | Root-level documents to update |
|---|---|---|
| P0 — Engineering foundation | `00-overview/`, repository conventions, ADRs | `repository-structure.md`, `documentation-index.md`, `implementation-roadmap.md`, `phase-plan.md` |
| P1 — Identity and platform foundation | `07-api-and-integration/`, `08-security-and-governance/`, `10-observability/` | `service-catalog.md`, `api-catalog.md`, `event-catalog.md`, `configuration-catalog.md`, `implementation-matrix.md` |
| P2 — Fleet and pilot management | `05-domain-specific/fleet-management/`, `05-domain-specific/pilot-management/` | `domain-model-catalog.md`, `state-machine-catalog.md`, `service-catalog.md`, `requirements-traceability-matrix.md` |
| P3 — Airspace foundation | `05-domain-specific/airspace/`, `05-domain-specific/conflict-management/` | `domain-model-catalog.md`, `workflow-catalog.md`, `api-catalog.md`, `architecture-traceability-matrix.md` |
| P4 — Mission orchestration | `05-domain-specific/missions/`, `04-distributed-systems/`, `16-workflows-and-state-machines/` | `service-dependency-map.md`, `state-machine-catalog.md`, `workflow-catalog.md`, `architecture-consistency-check.md` |
| P5 — Planning and safety | `05-domain-specific/route-planning/`, `05-domain-specific/safety/`, `05-domain-specific/operating-modes/`, `06-ai-and-autonomy/` | `domain-model-catalog.md`, `state-machine-catalog.md`, `workflow-catalog.md`, `requirements-traceability-matrix.md` |
| P6 — Telemetry and events | `03-data/`, `10-observability/`, `15-event-driven-architecture/` | `event-catalog.md`, `api-catalog.md`, `service-dependency-map.md`, `implementation-matrix.md` |
| P7 — Marketplace | `05-domain-specific/marketplace/`, `16-workflows-and-state-machines/` | `domain-model-catalog.md`, `workflow-catalog.md`, `api-catalog.md`, `event-catalog.md` |
| P8 — Operating modes and autonomy | `05-domain-specific/operating-modes/`, `05-domain-specific/safety/`, `06-ai-and-autonomy/`, `12-testing-and-simulation/` | `architecture-consistency-check.md`, `state-machine-catalog.md`, `workflow-catalog.md`, `requirements-traceability-matrix.md` |
| P9 — Production hardening | `08-security-and-governance/`, `09-reliability-and-resilience/`, `10-observability/`, `12-testing-and-simulation/`, `14-operations/`, `17-disaster-recovery/`, `18-runbooks/` | `operational-readiness-checklist.md`, `production-readiness-checklist.md`, `complexity-audit.md`, `implementation-matrix.md` |
| P10 — Regional expansion | `02-architecture/`, `03-data/`, `04-distributed-systems/`, `09-reliability-and-resilience/`, `17-disaster-recovery/` | `architecture-consistency-check.md`, `service-dependency-map.md`, `implementation-roadmap.md`, `final-summary.md` |

## Update rules

1. Update documents that define changed behavior in the same change set as the implementation where practical.
2. Update catalogs whenever a new service, API, event, configuration item, entity, state machine, or workflow is introduced.
3. Update traceability when requirements or acceptance tests change.
4. Update ADRs when an architectural decision is made, replaced, or materially revised.
5. Update readiness checklists with evidence, not assumptions.
6. Update diagrams when their underlying architecture or workflow changes.
7. Do not mark a document complete solely because it has been drafted; review and implementation alignment are separate activities.

## Change review

A phase review should identify documentation that was changed, documentation that remains intentionally unchanged, and any known inconsistencies deferred for resolution.
