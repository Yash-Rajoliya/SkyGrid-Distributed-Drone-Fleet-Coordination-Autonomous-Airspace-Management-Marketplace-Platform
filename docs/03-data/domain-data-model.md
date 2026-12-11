# Domain Data Model

## 1. Purpose

This document defines the principal domain entities and their relationships. It is a conceptual model, not a final SQL schema. Field types, indexes, constraints, and migration details are specified in the logical and physical data models.

## 2. Modeling Principles

- Every entity has a stable identifier.
- Every regionally owned operational entity has an explicit owner region and, where applicable, cell.
- Lifecycle-managed entities include status and version information.
- Time-dependent records distinguish event time, ingestion time, and persistence time.
- Commands and mission transitions retain correlation and causation identifiers.
- Spatial data uses a declared coordinate reference system and validated geometry.
- High-volume telemetry is modelled separately from transactional entity records.

## 3. Core Entities

### Organization and identity

- **Organization** — tenant or operating organization.
- **User** — human identity with organization membership.
- **ServicePrincipal** — workload identity used for service-to-service access.
- **RoleBinding** — scoped authorization relationship.
- **PilotSession** — authenticated control session with expiry and revocation state.

### Fleet and drone

- **Drone** — registered aircraft or vehicle, including manufacturer metadata, capabilities, registration, and current lifecycle status.
- **Fleet** — organizational grouping of drones.
- **FleetMembership** — time-bounded association between a drone and a fleet.
- **DroneCapability** — versioned capability declaration such as payload, endurance class, or supported control mode.
- **DroneAssignment** — authorized operational assignment, with owner and validity period.

### Airspace

- **AirspaceVolume** — a geographic or volumetric airspace definition.
- **AirspaceRestriction** — a time-bounded restriction or prohibition.
- **AirspaceReservation** — an approved reservation over a defined volume and time interval.
- **WeatherObservation** — time- and location-associated weather data with source and quality metadata.

### Marketplace

- **Listing** — service or capacity offered by an operator.
- **Reservation** — customer request and confirmed allocation.
- **PricingQuote** — price and assumptions captured for a quote.
- **SettlementRecord** — financial settlement status and references to the payment provider.
- **MarketplaceAuditEvent** — record of material listing, reservation, and settlement actions.

### Mission and planning

- **Mission** — operational objective, tenant, assigned region, current lifecycle state, and version.
- **MissionLeg** — segment of a mission route.
- **Waypoint** — planned spatial and temporal point with required constraints.
- **RoutePlan** — versioned candidate or approved route.
- **MissionAssignment** — relationship between a mission and its assigned drone or fleet.
- **MissionLease** — ownership epoch and expiry for the mission coordinator.
- **MissionTransition** — append-only record of a mission state transition and its cause.
- **PlanningArtifact** — planner input, output, version, constraints, and evaluation metadata.

### Command and safety

- **Command** — requested action with command ID, sequence, expiry, and mission correlation.
- **CommandReceipt** — evidence of delivery or acknowledgement from a transport or drone.
- **CommandOutcome** — reported or reconciled result of execution.
- **SafetyDecision** — versioned result from deterministic policy and safety evaluation.
- **AuthorizationDecision** — actor, scope, policy version, result, and reason.
- **EmergencyAction** — emergency stop, hold, return, land, or other approved intervention.
- **AuditRecord** — security- and safety-relevant action with actor, timestamp, and evidence references.

### Telemetry and history

- **TelemetryEvent** — normalized observation with drone identity, event time, sequence, schema version, and payload.
- **FlightSession** — logical interval representing a flight or operational session.
- **FlightTrackSegment** — bounded series or compacted representation of position and motion observations.
- **TelemetryArchiveManifest** — object location, time range, schema version, checksum, and record count.
- **AnomalyObservation** — detector output linked to source telemetry and detector version.
- **DataQualityIssue** — malformed, late, duplicated, or suspect records requiring classification.

## 4. Key Relationships

- Organization owns users, fleets, listings, and missions within its authorization scope.
- Fleet contains drones through time-bounded fleet membership.
- Mission has one or more route plans and mission legs.
- Mission assignments connect missions to drones or fleets.
- Mission transitions reference the mission version and owning region.
- A command belongs to a mission or authorized operational session and has a unique sequence scope.
- A safety decision references the proposed action, relevant constraints, and policy version.
- Telemetry events refer to a drone and optionally a flight session, mission, command, or event correlation.
- Archive manifests reference immutable historical objects and their source time ranges.
- Anomaly observations reference the telemetry or archive lineage used to produce them.

## 5. Lifecycle and Temporal Modeling

Use explicit state transitions instead of unrestricted status overwrites. Store `created_at`, `updated_at`, and domain-specific effective times where relevant. Event records should distinguish:

- `event_time`: when the observation or action occurred according to its source.
- `ingested_at`: when the platform received it.
- `persisted_at`: when it was durably stored.
- `processed_at`: when a consumer completed processing.

Store the source clock quality or estimated uncertainty where time precision affects conflict detection.

## 6. Tenant and Regional Ownership

Domain records must include the tenant scope needed for authorization. Regionally owned records include `owner_region` and may include `owner_cell`. The authoritative owner enforces uniqueness and lifecycle transitions. Read replicas and projections must preserve the owner reference.

## 7. Data Integrity

- Foreign keys and uniqueness constraints protect local relational integrity.
- Version columns or equivalent optimistic concurrency controls prevent lost updates.
- Idempotency records prevent duplicate business operations.
- Mission lease epochs and fencing tokens prevent stale owners from committing valid-looking transitions.
- Command sequences and expiry fields prevent stale or out-of-order commands from being treated as current.
- Geometry and time-range constraints validate reservations and airspace objects.
- Event schema versions support controlled evolution.

## 8. Deliberate Exclusions

This model does not prescribe final database columns for every entity, payment provider implementation, aircraft-specific control protocol, or jurisdiction-specific regulatory record. Those are elaborated in domain contracts, physical schemas, and deployment-specific compliance documentation.

## 9. Related Documents

- `logical-data-model.md`
- `physical-data-model.md`
- `telemetry-data-model.md`
- `historical-flight-data.md`
- `../02-architecture/service-ownership.md`
- `../04-distributed-systems/command-sequencing.md`