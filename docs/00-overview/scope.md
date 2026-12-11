
# Project Scope

## 1. Purpose

This document establishes the functional and technical scope of the Drone Fleet Coordination & Airspace Marketplace. It distinguishes the platform's intended capabilities from external responsibilities and future extensions.

## 2. In-Scope Capabilities

### 2.1 Fleet and pilot management
- Drone registration and lifecycle tracking.
- Fleet membership and capability profiles.
- Pilot profiles, certification, availability, and eligibility.
- Assignment validation and operational status tracking.

### 2.2 Airspace and route coordination
- Spatial and temporal airspace representation.
- Corridors, restrictions, reservations, and capacity.
- Candidate route planning and versioning.
- Conflict detection, classification, and resolution support.
- Validation against relevant operational constraints.

### 2.3 Mission orchestration
- Mission creation, validation, assignment, and lifecycle tracking.
- Resource coordination and mission ownership.
- Replanning, recovery, and reconciliation.
- Outcome verification based on defined evidence.

### 2.4 Operating modes and safety
- Human-controlled, assisted, semi-autonomous, supervised-autonomy, and fully autonomous modes.
- Explicit mode-transition rules.
- Human takeover and emergency preemption.
- Deterministic safety evaluation for applicable actions.
- Command authorization, integrity protection, expiry, and sequencing.

### 2.5 Marketplace
- Listings and price quotes.
- Commercial reservations.
- Payment-provider integration and reconciliation.
- Settlement workflows.
- Separation between commercial commitments and operational authorization.

### 2.6 Telemetry and events
- Telemetry ingestion and schema validation.
- Durable event publication and consumption.
- Derived analytics and search projections.
- Historical object storage, retention, and controlled replay.

### 2.7 Platform operations
- Cloud infrastructure and Kubernetes deployment.
- Infrastructure as code.
- Authentication, authorization, and audit.
- Metrics, logs, traces, dashboards, and alerts.
- Backup, recovery, regional isolation, and runbooks.
- Automated testing, simulation, and capacity verification.

## 3. Out-of-Scope Baseline

Unless explicitly added through an approved scope change, the project does not include:
- Manufacturing or certifying aircraft hardware.
- Replacing onboard flight controllers or independent emergency mechanisms.
- Guaranteeing physical safety under every environmental condition.
- Automatically obtaining regulatory approvals across all jurisdictions.
- Providing universal air traffic control for all aircraft types.
- Unrestricted AI control of physical systems.
- Mandatory active-active multi-cloud deployment from the initial milestone.
- Achieving every aspirational scale target in the first release.

## 4. External Integrations

The architecture may integrate with identity providers, drone communication protocols, payment providers, weather sources, and airspace data systems. Each integration requires a defined contract, trust model, failure policy, and test strategy.

The existence of an integration boundary in the architecture does not mean that a production integration has been implemented.

## 5. Implementation Scope by Maturity

### Foundation
Establish repository standards, domain contracts, authentication foundations, build/test automation, data ownership, and observability conventions.

### Core workflow
Implement fleet, pilot, airspace, mission, route-validation, and command-lifecycle capabilities with deterministic test scenarios.

### Distributed operation
Introduce durable event processing, idempotency, reconciliation, regional ownership, and tested recovery paths.

### Advanced capabilities
Add broader autonomy, optimization, marketplace sophistication, and higher-scale deployment only after core correctness and operational controls are demonstrated.

## 6. Scope Changes

A scope change must identify:
- The capability being added or removed.
- The requirement and stakeholder justification.
- Domain and service ownership.
- Security and safety implications.
- Data, API, event, and infrastructure changes.
- Test and acceptance evidence.
- Delivery, cost, and operational impact.

## 7. Scope Completion

A capability is not complete merely because its interface or diagram exists. Completion requires the agreed implementation, contract, tests, documentation, and operational evidence for the maturity level being claimed.
