
# Service Catalog

## 1. Purpose

This catalog defines the proposed logical service boundaries and primary responsibilities. It is not a claim that every service is already deployed as a separate process.

Services should be split into independent deployables when there is a clear need for independent scaling, fault isolation, security boundaries, release cadence, or team ownership. The initial implementation may combine some responsibilities while preserving logical boundaries.

## 2. Core services

| Service | Primary responsibilities | Authoritative data or ownership | Key dependencies |
|---|---|---|---|
| Identity | Users, service identities, authentication integration, access policies | Identity and access records within its domain | Identity provider, audit |
| API Gateway | Request routing, authentication enforcement integration, quotas, request correlation | Gateway configuration, not domain business records | Identity, domain services |
| Fleet | Drone registry, capabilities, lifecycle, fleet membership, health records | Drone and fleet records | Identity, PostgreSQL, event infrastructure |
| Pilot | Pilot profiles, certification, availability, assignment eligibility | Pilot and certification records | Identity, fleet, mission |
| Airspace | Zones, corridors, restrictions, capacity, reservations where assigned | Airspace geometry and restriction records | PostGIS, external restriction feeds, mission |
| Marketplace | Listings, commercial terms, pricing, reservation and financial workflow state | Marketplace records and financial workflow state | Airspace, payment provider, audit |
| Mission Orchestrator | Mission lifecycle, assignment coordination, ownership, reconciliation | Mission state and ownership metadata | Fleet, pilot, airspace, planning, safety |
| Planning Engine | Candidate route generation, route scoring, route versioning | Route plans or planning artifacts as explicitly assigned | Airspace, weather, drone capabilities |
| Conflict Engine | Detecting and classifying route, corridor, altitude, and temporal conflicts | Conflict assessments and resolution records as assigned | Airspace, route plans |
| Safety Engine | Deterministic safety policy evaluation and validation | Versioned safety policy and evaluation evidence as assigned | Authoritative operational state, policy configuration |
| Command Service | Command authorization, sequencing, signing, expiry, delivery tracking | Command lifecycle and integrity metadata | Safety, identity, signing keys, drone connectivity |
| Telemetry Gateway | Receiving and validating drone telemetry | Ingestion receipt state if persisted | Drone connections, schemas, Kafka |
| Telemetry Processor | Enrichment, normalization, routing, aggregation, and storage sinks | Derived processing checkpoints and projections | Kafka, S3, OpenSearch, PostgreSQL where applicable |
| Notification | Operational and user notifications | Delivery attempts and notification preferences as assigned | Event infrastructure, notification providers |
| Audit | Durable records of security-sensitive and critical business actions | Audit records and integrity metadata | Domain event producers, identity, storage |

## 3. Supporting capabilities

These may initially be libraries, modules, workers, or separate services depending on workload and ownership needs.

| Capability | Responsibility | Boundary rule |
|---|---|---|
| Autonomy Policy | Evaluate whether a proposed autonomous action is allowed | Cannot bypass safety validation or command authorization |
| Fleet Optimization | Recommend assignments, charging, batching, and repositioning | Recommendations are subject to domain constraints |
| Payment Adapter | Encapsulate payment-provider integration | Provider status does not by itself define mission completion |
| Event Publisher | Reliable publication of domain events | Must align with the authoritative state transaction |
| Configuration/Policy Management | Version and distribute operational policies | Safety-sensitive changes require approval and audit |
| Simulation Runner | Execute repeatable simulated missions and failure scenarios | Simulation evidence must be labeled separately from real-flight evidence |

## 4. Ownership rules

1. Each service owns its domain behavior and write paths.
2. Other services use published APIs or events rather than directly modifying its tables.
3. Shared libraries contain reusable technical primitives, not hidden business authority.
4. Cross-service workflows use explicit orchestration, idempotency, and compensation where required.
5. Read models may be replicated, but their staleness and rebuild strategy must be documented.
6. Every service must define health signals, timeouts, security requirements, and failure behavior.

## 5. Service maturity

A service is ready for independent production operation only when it has a defined owner, deployable artifact, configuration contract, API/event contracts, data migration strategy, automated tests, observability, rollback plan, and operational runbook.

## 6. Deployment flexibility

Logical service boundaries do not require every component to be deployed independently from the first milestone. Deployment topology should evolve in response to validated scaling and fault-isolation needs without collapsing domain ownership boundaries.
