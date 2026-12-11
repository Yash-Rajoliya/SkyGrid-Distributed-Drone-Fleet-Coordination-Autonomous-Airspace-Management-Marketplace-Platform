
# Service Decomposition

## 1. Purpose

This document explains how the platform's responsibilities are divided into logical services and how decomposition decisions should be made.

The objective is to establish clear domain ownership and appropriate fault and scaling boundaries without creating unnecessary distributed-system complexity.

## 2. Decomposition Principles

A responsibility should become an independent service when one or more of these factors justify it:
- Independent scaling requirements.
- Distinct domain ownership.
- A meaningful security or trust boundary.
- Independent deployment or release cadence.
- A different availability or failure-isolation requirement.
- A distinct runtime or resource profile.
- A clear operational owner.

A separate class, package, or logical component does not automatically need its own deployment.

## 3. Core Service Boundaries

| Service | Core responsibility | Must not become the owner of |
|---|---|---|
| Identity | Identity and access management | Mission or drone lifecycle |
| Fleet | Drone and fleet records | Pilot certification or mission execution |
| Pilot | Pilot qualification and availability | Drone lifecycle |
| Airspace | Airspace geometry, restrictions, capacity, and assigned reservations | Commercial payment state |
| Marketplace | Listings and commercial workflows | Flight authorization |
| Mission Orchestrator | Mission lifecycle and cross-domain coordination | Another service's authoritative records |
| Planning Engine | Candidate route generation and plan versioning | Final command authorization |
| Conflict Engine | Conflict assessment and resolution proposals | Unreviewed physical execution |
| Safety Engine | Deterministic evaluation of defined safety constraints | User identity lifecycle |
| Command Service | Command authorization workflow, sequencing, integrity, and delivery tracking | Unvalidated autonomous decision generation |
| Telemetry Gateway | Message ingress and protocol validation | Unrelated domain lifecycle |
| Telemetry Processor | Event enrichment and historical processing | Authoritative mission transitions without the owning workflow |
| Audit | Protected audit records and retrieval | General business-domain mutation |
| Notification | Delivery of approved notifications | Authoritative workflow state |

## 4. Avoiding Over-Decomposition

Before introducing a service, assess:
- Whether its data and behavior have independent ownership.
- Whether network communication is necessary.
- Whether a module within an existing service is sufficient.
- Whether separate deployment creates meaningful isolation.
- Whether the team can operate another production component.
- Whether the new boundary makes testing or recovery harder.
- Whether a measurable benefit justifies its cost.

## 5. Avoiding Under-Decomposition

Do not combine unrelated domains into a shared authority merely to reduce service count. Direct database writes across domains, shared mutable business logic, and ambiguous ownership create hidden coupling that becomes difficult to test and recover.

## 6. Cross-Service Coordination

Mission Orchestrator coordinates mission lifecycle and relevant workflow steps. Other services retain their own authoritative state and enforce their own invariants.

A cross-service workflow must define request identifiers, idempotency, state transitions, timeout behavior, durable events, compensation, and reconciliation.

## 7. Deployment Evolution

Initial deployments may combine logical components when independent operation is not yet justified. Separation can be introduced later if contracts, data ownership, observability, and migration plans are defined.

The migration must preserve domain semantics and must not create temporary dual authority over the same entity.

## 8. Acceptance

A decomposition decision is accepted when service boundaries, ownership, interfaces, dependencies, operational costs, and failure behavior are documented and reviewed.
