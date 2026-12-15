# Operational Readiness

## 1. Purpose

Establish evidence required before a service, regional cell or operational capability is accepted for production.

## 2. Readiness Domains

- Service ownership and on-call coverage.
- Architecture and dependency documentation.
- Security, identity and secret management.
- Deployment, migration and rollback procedures.
- Metrics, logs, traces and actionable alerts.
- Capacity and performance validation.
- Backup, restore and disaster recovery.
- Failure handling and regional ownership.
- Safety regression and mission reconciliation.
- Access control, audit and data retention.

## 3. Minimum Evidence

The readiness review should include a service catalog entry, dependency map, approved SLOs where applicable, dashboard links, alert tests, runbooks, release history, recovery test evidence and unresolved risk register.

## 4. Safety-Sensitive Readiness

Verify command authorization, signing, expiry, sequence enforcement, ownership fencing, deterministic safety gates, human takeover, emergency handling and uncertain-outcome reconciliation.

## 5. Failure Drills

Demonstrate selected failure scenarios, including dependency outage, worker termination, stale telemetry, backlog growth and loss of a regional cell. Validate recovery rather than only detecting the fault.

## 6. Access and Governance

Confirm production access is approved, logged and least-privilege. Ensure policy and configuration changes have owners, versions and review requirements.

## 7. Acceptance Outcomes

Use explicit outcomes such as approved, approved with documented conditions, blocked or rejected. Conditions need an owner and due date. Safety-critical blockers cannot be waived by a general readiness score.

## 8. Ongoing Readiness

Repeat readiness checks after major architecture changes, significant incidents, ownership transitions or changes in operating scope. Production readiness is maintained, not achieved permanently through one review.