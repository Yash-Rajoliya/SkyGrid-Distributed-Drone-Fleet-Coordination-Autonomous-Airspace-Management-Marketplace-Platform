# Service Ownership

## 1. Purpose

Make accountability for software, dependencies, operational procedures and incident resolution explicit.

## 2. Required Ownership

Every production service should identify:

- Engineering owner.
- Operational/on-call owner.
- Business or domain owner where applicable.
- Security contact.
- Critical dependencies and their owners.
- Escalation path.
- Repository and deployment pipeline.
- Runbooks and dashboards.
- Recovery and rollback procedures.

## 3. Responsibility Model

| Activity | Primary responsibility |
|---|---|
| Code correctness and maintenance | Service engineering owner |
| Deployment and release readiness | Service owner with release/platform support |
| Infrastructure availability | Platform/infrastructure owner |
| Domain-state correctness | Owning domain service and its engineering team |
| Mission ownership transition | Authorized mission orchestration workflow |
| Safety-policy approval | Designated safety authority |
| Incident coordination | Assigned incident commander |
| Post-incident corrective actions | Accountable service and incident owners |

The organization must map these responsibilities to named roles and approval processes.

## 4. Shared Dependencies

Shared services such as Kafka, identity, PostgreSQL infrastructure, networking and observability need clear service-level boundaries. Consumer teams should not independently change shared infrastructure without coordination.

## 5. Handoffs

Document when an issue transfers between teams, what evidence is required and who retains incident ownership. A handoff must not leave an active incident without an accountable coordinator.

## 6. Runbook Requirements

Runbooks must state prerequisites, permissions, impact, execution steps, validation, abort conditions and escalation. Safety-sensitive runbooks require appropriate review and periodic exercises.

## 7. Ownership Changes

Update service catalogs, on-call routing, permissions and recovery documentation when ownership changes. Verify the handoff rather than relying solely on repository metadata.

## 8. Audit

Retain evidence of ownership approvals and production access changes according to organizational policy.