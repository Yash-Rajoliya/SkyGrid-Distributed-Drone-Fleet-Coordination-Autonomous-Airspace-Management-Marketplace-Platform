
# Availability Requirements

## 1. Purpose

This document defines availability and continuity requirements for services and workflows. Availability objectives must be specified by service criticality rather than applying a single uptime target to the entire platform.

## 2. Availability Principles

- Distinguish user-visible availability from internal component health.
- Define which operations must remain available during a dependency failure.
- Prefer regional fault isolation over unnecessary global dependency chains.
- Do not trade mandatory safety checks for availability.
- Make degraded operation explicit and observable.
- Validate recovery behavior through exercises, not configuration claims alone.

## 3. Service Criticality Classes

| Class | Examples | Expected design emphasis |
|---|---|---|
| Critical operational control | Applicable safety evaluation, command authorization, emergency-control path | Safety integrity, bounded response, explicit failure behavior |
| Mission coordination | Mission state, ownership, assignment, reconciliation | Durable state, concurrency control, recovery |
| Core domain services | Fleet, pilot, airspace, reservation | Transaction integrity, availability, controlled degradation |
| Asynchronous processing | Telemetry consumers, projections, notifications | Durable buffering, lag monitoring, replay |
| Analytical and historical access | Search, dashboards, reporting | Rebuildable projections, bounded impact on core operations |

The exact classification of each component must be approved in its service-level documentation.

## 4. Requirements

### AVAIL-001 — Service objectives
Each production service MUST define an availability objective appropriate to its criticality and dependencies.

### AVAIL-002 — Dependency mapping
Services MUST document critical synchronous dependencies and the effect of their failure.

### AVAIL-003 — Regional isolation
A regional failure SHOULD NOT automatically disable independent regions whose required dependencies remain healthy.

### AVAIL-004 — Safe degradation
If a mandatory safety or authorization dependency is unavailable, affected protected actions MUST follow the defined safe behavior.

### AVAIL-005 — Recovery
Critical services MUST define restart, recovery, and data reconciliation procedures.

### AVAIL-006 — Dependency isolation
Services SHOULD use bounded timeouts, concurrency limits, and circuit breakers or equivalent controls where justified.

### AVAIL-007 — Availability measurement
Availability MUST be measured using defined user-visible or workflow-level indicators, not inferred only from process uptime.

## 5. Service-Level Objectives

Each service owner must specify:
- The eligible request or workflow population.
- Successful and unsuccessful outcomes.
- Measurement interval.
- Exclusions and maintenance policy.
- Dependency attribution.
- Alert thresholds and error-budget handling.

Numerical SLOs must be set after criticality, business expectations, and measured dependency behavior are established. No universal availability percentage is asserted by this document.

## 6. Degraded Operation

A service must define which functions can continue when non-critical dependencies fail. Examples may include delayed analytics, deferred notifications, or read-only access to a clearly marked stale projection.

A stale projection must not be used for a safety-sensitive decision unless the applicable policy explicitly permits it and its freshness requirements are satisfied.

## 7. Regional Failure

Regional failover must consider data ownership, lease validity, fencing, outstanding commands, telemetry freshness, and external physical outcomes. Reassigning a mission to a new service instance is not sufficient proof that the new instance has safe authority to resume execution.

## 8. Verification

Availability evidence should include:
- Dependency failure injection.
- Restart and recovery exercises.
- Regional isolation tests.
- Measured recovery time.
- Data integrity and reconciliation results.
- Alert delivery and runbook execution evidence.

## 9. Acceptance

Availability readiness requires approved SLOs, tested failure behavior, and evidence that recovery does not violate safety, authorization, or authoritative ownership constraints.
