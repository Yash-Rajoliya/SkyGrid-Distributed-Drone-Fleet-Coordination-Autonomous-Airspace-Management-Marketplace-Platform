
# Documentation Index

## Purpose

This index is the entry point for engineering, architecture, implementation, verification, security, and operations documentation.

## Root-level governance documents

| Document | Responsibility |
|---|---|
| `README.md` | Platform overview and documentation conventions |
| `documentation-index.md` | Navigation through the documentation set |
| `implementation-matrix.md` | Requirement-to-implementation status tracking |
| `architecture-consistency-check.md` | Cross-document architecture invariants |
| `repository-structure.md` | Intended repository organization |
| `technology-decisions.md` | Summary of technology choices and rationale |
| `implementation-roadmap.md` | Delivery sequencing and dependencies |
| `README-outline.md` | Planned project-level README structure |
| `final-summary.md` | Consolidated architecture and delivery summary |
| `phase-plan.md` | Phase definitions, exit criteria, and dependencies |
| `phase-to-documentation-matrix.md` | Mapping from delivery phases to documentation |
| `requirements-traceability-matrix.md` | Requirement-to-design-to-test traceability |
| `architecture-traceability-matrix.md` | Component and interface traceability |
| `service-catalog.md` | Service responsibilities, ownership, and dependencies |
| `service-dependency-map.md` | Synchronous and asynchronous dependency overview |
| `domain-model-catalog.md` | Canonical domain entities and relationships |
| `state-machine-catalog.md` | Domain state machines and transition authorities |
| `workflow-catalog.md` | Cross-service business and operational workflows |
| `api-catalog.md` | API surface inventory |
| `event-catalog.md` | Domain event inventory |
| `configuration-catalog.md` | Configuration ownership and change controls |
| `operational-readiness-checklist.md` | Readiness before operational handover |
| `production-readiness-checklist.md` | Evidence required before production release |
| `complexity-audit.md` | Complexity, coupling, and operational burden review |

## Documentation categories

### Product and system foundations

- `00-overview/`: product context, goals, actors, assumptions, and vocabulary.
- `01-requirements/`: functional, non-functional, safety, autonomy, and capacity requirements.

### Core platform design

- `02-architecture/`: system architecture, regional cells, control/data planes, and service boundaries.
- `03-data/`: domain data, storage selection, ownership, partitioning, retention, and recovery.
- `04-distributed-systems/`: consistency, leases, idempotency, command ordering, backpressure, and failover.

### Domain behavior

- `05-domain-specific/fleet-management/`
- `05-domain-specific/pilot-management/`
- `05-domain-specific/airspace/`
- `05-domain-specific/marketplace/`
- `05-domain-specific/missions/`
- `05-domain-specific/operating-modes/`
- `05-domain-specific/safety/`
- `05-domain-specific/conflict-management/`
- `05-domain-specific/route-planning/`
- `05-domain-specific/fleet-optimization/`

### Cross-cutting engineering

- `06-ai-and-autonomy/`: model lifecycle, agent orchestration, autonomy policy, and safety boundaries.
- `07-api-and-integration/`: API contracts and integrations.
- `08-security-and-governance/`: identity, access, cryptography, audit, privacy, and supply-chain security.
- `09-reliability-and-resilience/`: fault domains, degradation, health, and recovery.
- `10-observability/`: telemetry, SLI/SLO definitions, dashboards, and alerting.
- `11-performance/`: workload models, benchmarking, and scaling.
- `12-testing-and-simulation/`: test strategy, simulation, hardware-in-the-loop, and deterministic replay.
- `13-infrastructure-and-deployment/`: cloud, Kubernetes, IaC, CI/CD, and release safety.
- `14-operations/`: incident response, service ownership, and operational procedures.
- `15-event-driven-architecture/`: schemas, topics, delivery guarantees, and replay.
- `16-workflows-and-state-machines/`: workflow persistence, transitions, compensation, and recovery.
- `17-disaster-recovery/`: recovery objectives, restoration, and reconciliation.
- `18-runbooks/`: operational response instructions.

### Cross-cutting references

- `diagrams/`: platform-level Mermaid diagrams.
- `adrs/`: accepted, proposed, superseded, or rejected architecture decisions.

## Recommended reading paths

### Product and architecture onboarding

1. `README.md`
2. `00-overview/project-overview.md`
3. `00-overview/goals-and-non-goals.md`
4. `01-requirements/functional-requirements.md`
5. `01-requirements/safety-requirements.md`
6. `02-architecture/high-level-architecture.md`
7. `02-architecture/regional-architecture.md`
8. `02-architecture/cell-based-architecture.md`

### Implementing a service

1. Relevant requirements.
2. `02-architecture/service-boundaries.md`
3. `02-architecture/service-ownership.md`
4. Relevant domain specifications.
5. `api-catalog.md` and `event-catalog.md`
6. `03-data/data-consistency-boundaries.md`
7. `04-distributed-systems/idempotency.md`
8. Relevant testing and observability documents.

### Safety and autonomy work

1. `01-requirements/safety-requirements.md`
2. `01-requirements/autonomy-requirements.md`
3. `01-requirements/human-control-requirements.md`
4. `05-domain-specific/operating-modes/`
5. `05-domain-specific/safety/`
6. `06-ai-and-autonomy/deterministic-safety-boundaries.md`
7. `08-security-and-governance/command-signing.md`
8. `12-testing-and-simulation/safety-regression-testing.md`

### Production operations

1. `operational-readiness-checklist.md`
2. `production-readiness-checklist.md`
3. `10-observability/service-level-objectives.md`
4. `14-operations/incident-management.md`
5. `17-disaster-recovery/`
6. `18-runbooks/`

## Document ownership and maintenance

Each document should identify its accountable team or role when ownership is assigned in the implementation. Cross-cutting documents should be maintained jointly by the relevant service owners and architecture owner.

A document is not considered implementation evidence merely because it describes a capability. Actual status belongs in the implementation matrix and must link to verifiable evidence.
