
# Logical Architecture

## 1. Purpose

This document describes the platform's logical components independently of their physical deployment topology. It defines responsibility boundaries and the main flows between components.

## 2. Logical Components

### Experience and access
- Web applications for fleet, mission, marketplace, and operations workflows.
- API gateway for routing, request limits, and correlation.
- Identity integration for authentication and workload identity.

### Core domain services
- Fleet service for drone and fleet lifecycle.
- Pilot service for certification and eligibility.
- Airspace service for zones, restrictions, capacity, and reservations.
- Marketplace service for listings, quotes, commercial reservations, and payment workflows.
- Mission Orchestrator for mission lifecycle, assignment, ownership, and reconciliation.

### Planning and safety
- Planning Engine for candidate routes and plan versions.
- Conflict Engine for spatial-temporal conflict assessments.
- Autonomy Policy capability for evaluating permitted actions and operating modes.
- Safety Engine for deterministic safety constraints.
- Command Service for authorization, sequencing, integrity protection, delivery tracking, and command lifecycle.

### Telemetry and operations
- Telemetry Gateway for protocol and message validation.
- Telemetry Processor for enrichment, routing, and historical processing.
- Audit capability for significant actions and decisions.
- Notification capability for approved alerts and user notifications.
- Observability pipeline for logs, metrics, and traces.

## 3. Logical Flow

1. A client submits a request through an approved API.
2. The request is authenticated and routed to the owning service.
3. The service validates authorization and domain invariants.
4. Required changes are committed within the service's authoritative data boundary.
5. Durable events are published for designated asynchronous consumers.
6. Orchestration coordinates cross-service workflows and records progress.
7. Planning and conflict components produce candidate results.
8. Applicable policy, safety, and command controls determine whether execution may proceed.
9. Telemetry and acknowledgments provide evidence for mission-state reconciliation.
10. Derived projections and historical stores support operations and analysis.

## 4. Logical Separation Rules

- A service may query another domain but must not directly mutate that domain's authoritative tables.
- A planning result does not constitute an authorization decision.
- A safety evaluation does not replace identity or mission-ownership checks.
- A payment result does not constitute airspace or mission authorization.
- A telemetry observation does not automatically prove mission completion.
- An event consumer must not assume that message receipt means every dependent workflow is complete.

## 5. Interaction Styles

Use synchronous APIs for bounded request/response operations that need immediate results. Use asynchronous events for durable notification, projections, telemetry pipelines, and other workflows that tolerate eventual consistency.

Long-running workflows should persist state and define retry, compensation, and reconciliation behavior. The implementation must not rely on in-memory callbacks as the sole record of workflow progress.

## 6. Logical-to-Physical Mapping

A logical component may initially be deployed together with related components when the deployment scope is small. Its domain ownership, contract, and test boundary must remain clear.

Separate deployment is justified when independent scaling, release cadence, security, fault isolation, or operational ownership provides a measurable benefit.

## 7. Verification

Validate the logical architecture through dependency review, contract tests, integration tests, authorization tests, fault injection, and architecture-consistency checks.
