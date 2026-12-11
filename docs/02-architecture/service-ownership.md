
# Service Ownership

## 1. Purpose

This document defines service and data ownership rules. Ownership is both a software architecture responsibility and an operational accountability.

## 2. Ownership Model

Each service must have:
- An accountable engineering or platform owner.
- A defined business or technical responsibility.
- An authoritative data boundary.
- Published interface and event contracts.
- A security and operational contact.
- A release and recovery process.

The owner is responsible for correctness and lifecycle management, even when infrastructure is operated by a shared platform team.

## 3. Domain Ownership

| Domain | Primary owner | Ownership responsibilities |
|---|---|---|
| Identity | Identity service | Identity records and access lifecycle |
| Fleet | Fleet service | Drone records, capabilities, fleet membership |
| Pilot | Pilot service | Pilot profiles and certification/eligibility data |
| Airspace | Airspace service | Zones, restrictions, capacity, assigned reservation state |
| Marketplace | Marketplace service | Listings, quotes, commercial reservations, payment workflow |
| Mission | Mission Orchestrator | Mission lifecycle and ownership metadata |
| Planning | Planning Engine | Candidate plans and planning artifacts assigned to the domain |
| Conflict | Conflict Engine | Conflict assessments and resolution proposals |
| Safety | Safety Engine / designated safety-policy owner | Policy evaluation and associated evidence |
| Command | Command Service | Command lifecycle, sequence, expiry, and delivery records |
| Telemetry | Telemetry components | Ingestion and processing state within assigned boundaries |
| Audit | Audit capability | Audit records and retention/access controls |

If a record spans multiple domains, each field and transition must have an explicit ownership model rather than a vague shared-owner designation.

## 4. Operational Ownership

Service owners must maintain:
- Build and deployment instructions.
- Configuration and secrets contracts.
- Health checks and dashboards.
- Alerts and runbooks.
- SLOs and capacity assumptions.
- Dependency and failure maps.
- Data migration and restore procedures.
- Known limitations and accepted risks.

## 5. Changes in Ownership

Moving ownership requires:
1. An approved change proposal.
2. A migration plan for authoritative records.
3. API and event contract updates.
4. Read/write authority transfer.
5. Reconciliation and validation.
6. Removal of stale write access.
7. Updated monitoring, runbooks, and documentation.

Temporary dual-write authority must not be introduced without a specifically reviewed consistency protocol.

## 6. Cross-Team Interfaces

The owning service is accountable for contract semantics and compatibility. Consumers are accountable for using the contract correctly, handling documented failure modes, and communicating compatibility issues.

## 7. Acceptance

Ownership is established only when both domain authority and operational accountability are explicit. A service without an accountable owner, recovery path, or contract boundary is not ready for independent production operation.
