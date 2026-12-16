
# Architecture Decision Records

## Purpose

This directory records significant architecture decisions for the Drone Fleet Coordination & Airspace Marketplace. ADRs capture the context, decision, alternatives, trade-offs, consequences, and status of choices that affect multiple services or operational boundaries.

## Decision Status

- **Accepted** — the decision is approved for the current architecture baseline.
- **Proposed** — the decision requires review or approval.
- **Superseded** — a later ADR replaces this decision.
- **Deprecated** — the decision is no longer recommended.

Status reflects the documented design baseline, not proof of production implementation.

## ADR Index

| ADR | Decision |
|---|---|
| ADR-001 | AWS as the primary cloud |
| ADR-002 | Kafka for event streaming |
| ADR-003 | PostgreSQL for control-plane system of record |
| ADR-004 | Redis for cache and ephemeral state |
| ADR-005 | S3 for historical data |
| ADR-006 | OpenSearch for analytics |
| ADR-007 | Kubernetes for orchestration |
| ADR-008 | Regional-cell architecture |
| ADR-009 | PostGIS for spatial data |
| ADR-010 | AI is advisory; safety is authoritative |
| ADR-011 | Human takeover and emergency preemption |
| ADR-012 | Single-region-first rollout |

## Conventions

Each ADR should contain:

1. Title, identifier, status, and decision date or review status.
2. Context and the problem being solved.
3. Decision and architectural scope.
4. Alternatives considered.
5. Trade-offs and consequences.
6. Security, reliability, safety, and operational implications.
7. Validation criteria and review triggers.
8. Related ADRs and diagrams.

Dates, performance measurements, compliance approvals, and production rollout claims must be based on actual project evidence. Do not invent them.

## Cross-Cutting Constraints

- PostgreSQL is authoritative for durable transactional control-plane state.
- Redis contains ephemeral or rebuildable hot state; it is not the sole authority for mission ownership.
- Kafka provides durable event streaming under configured retention and replication policies, not universal exactly-once physical effects.
- S3 stores historical and replay-oriented data; restoration must preserve provenance and integrity.
- OpenSearch is an analytical/query projection, not the source of truth for operational authorization.
- Regional cells own regional mission execution and data-plane decisions.
- AI-generated decisions cannot bypass authorization, deterministic safety validation, command sequencing, signing, or emergency preemption.
- Human takeover and emergency behavior must be explicitly authorized, auditable, and evidence-verified.

## Change Process

When an accepted decision changes, create a new ADR explaining the change and identifying the ADR it supersedes. Update affected architecture, service, data, security, operational, and deployment documentation in the same change set.

An ADR documents intent. Implementation, testing, deployment, and operational readiness must be verified separately.
