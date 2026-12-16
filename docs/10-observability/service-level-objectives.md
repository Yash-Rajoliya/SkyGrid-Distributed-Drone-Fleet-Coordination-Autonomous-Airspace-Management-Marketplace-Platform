# Service-Level Objectives

## 1. Purpose

Service-level objectives (SLOs) define the target range of performance or reliability for a service over an evaluation window.

Objectives must reflect operational criticality and user needs, not merely what current infrastructure happens to achieve.

## 2. SLO definition

Each SLO specifies:
- Service and supported capability.
- SLI and measurement method.
- Target and evaluation window.
- Applicable region, tenant class, and service tier.
- Exclusions and maintenance treatment.
- Data-quality requirements.
- Error-budget policy.
- Owner and review cadence.

Numerical targets must be explicitly approved for each service. This document does not invent universal uptime, latency, or recovery commitments.

## 3. Objective categories

Potential objectives include:
- API availability and latency.
- Event processing freshness.
- Mission workflow correctness and completion.
- Authoritative-state read and write availability.
- Telemetry ingestion freshness.
- Incident detection and recovery.
- Regional recovery and reconciliation.
- Audit-event durability and delivery.

A single platform-wide uptime objective is insufficient for all these capabilities.

## 4. Error budgets

Where appropriate, use an error budget to balance release velocity and reliability work. Define what happens when the budget is consumed, including release restrictions, incident review, and corrective actions.

Safety constraints are not an error budget. A consumed availability budget cannot justify skipping required safety validation or authorization.

## 5. Dependencies and multi-region objectives

Document dependency assumptions and correlated failure risks. Distinguish the availability of a regional endpoint from the correctness of its authoritative state and the availability of the physical command path.

## 6. Review and governance

Review SLOs after material architecture changes, incident trends, changes in operating mode, or changes to user expectations. Retire obsolete objectives only through an approved change process.

## 7. Acceptance criteria

SLOs have owners, validated measurement queries, approved targets, and actionable error-budget policies. Safety and correctness requirements remain mandatory independently of SLO attainment.
