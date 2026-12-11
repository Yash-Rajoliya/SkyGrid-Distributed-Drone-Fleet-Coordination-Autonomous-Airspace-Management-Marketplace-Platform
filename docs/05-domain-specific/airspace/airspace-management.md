# Airspace Management

## 1. Purpose

Airspace Management represents the spatial and temporal constraints under which drone operations may be planned and conducted. It provides versioned airspace zones, corridors, temporary restrictions, capacity information, slot allocation, and reservations to mission planning and execution services.

Airspace data is safety-critical. The service must distinguish authoritative restrictions from planning estimates and derived spatial indexes.

## 2. Responsibilities

- Maintain versioned airspace zones and geometry.
- Represent corridors, operational volumes, and time windows.
- Ingest and validate temporary or emergency restrictions.
- Calculate capacity for defined spatial and temporal resources.
- Allocate slots using concurrency control.
- Create, amend, expire, and cancel reservations.
- Publish airspace changes with effective times and source provenance.
- Support spatial queries and conflict-checking inputs.
- Preserve audit evidence for changes and allocation decisions.

## 3. Non-Responsibilities

Airspace Management does not independently:
- Prove a drone is physically following a route.
- Guarantee a planned route remains safe after conditions change.
- Replace real-time conflict detection or deterministic safety validation.
- Authorize a command merely because a reservation exists.
- Treat stale maps or delayed restriction feeds as current truth.

## 4. Domain Entities

| Entity | Purpose |
|---|---|
| AirspaceZone | Geographic volume and rule classification |
| Corridor | Defined spatial route or operating volume |
| AirspaceRestriction | Temporary, scheduled, or emergency limitation |
| CapacityResource | Spatial/time resource with allocation constraints |
| AirspaceSlot | Bounded allocation opportunity |
| AirspaceReservation | Claim on a slot or resource for an operation |
| AirspaceVersion | Immutable or versioned snapshot of applicable data |
| AirspaceDecision | Explainable result of evaluating a proposed operation |

## 5. Geometry and Time

Use validated coordinate reference systems and explicit geometry types. Apply altitude reference conventions consistently; altitude values without a known datum must not be compared as if equivalent.

Every time-sensitive record defines effective start and end times, source timestamp, ingestion timestamp, and expiry or review policy. A restriction's publication time is not necessarily its effective time.

## 6. Data Ownership

The regional airspace authority owns operational records for its jurisdiction. Global services may distribute approved reference data, coordinate cross-region discovery, and aggregate reporting, but must not silently become competing writers for regional reservations.

PostgreSQL/PostGIS stores authoritative geometry and reservation records. Spatial indexes and cached projections accelerate queries but do not replace final validation against current authoritative data.

## 7. Evaluation Workflow

1. Identify the proposed route, altitude range, time window, drone capabilities, and operating mode.
2. Resolve the applicable airspace data version and jurisdiction.
3. Evaluate zones, restrictions, corridor constraints, and temporal validity.
4. Check capacity and reservation conflicts.
5. Return a versioned decision with conflicts and evidence references.
6. Reserve capacity where required.
7. Revalidate before mission activation and during operation when material conditions change.

## 8. Reservations and Concurrency

Reservations must be protected against overlapping allocations within the defined resource and time scope. Use database constraints, transactions, or an authoritative slot-allocation service. A read-only capacity check is not a reservation.

Reservation expiry, renewal, amendment, cancellation, and release must be explicit and auditable. A reservation is not an unconditional guarantee of future flight authorization.

## 9. Dynamic Updates

New restrictions, emergency notices, weather constraints, and authoritative corrections may invalidate previously valid plans. Updates must be versioned, distributed with effective-time metadata, and propagated to affected mission workflows.

When the platform cannot establish whether a safety-critical restriction feed is sufficiently current, the affected operation must follow a conservative policy rather than assume no restriction exists.

## 10. Safety Integration

Airspace evaluation is one input to a broader safety decision. Mission planning, conflict detection, and the command boundary must account for applicable current constraints. AI may suggest route alternatives but cannot override restrictions or deterministic conflict rejection.

## 11. Acceptance Criteria

- Spatial calculations use documented geometry and altitude conventions.
- Effective time and source freshness are visible in evaluation results.
- Concurrent requests cannot overbook protected slot resources.
- Restriction updates invalidate affected plans or trigger reassessment.
- Stale caches cannot authorize protected operations.
- All reservation and restriction changes are auditable.

## 12. Related Documents

- `airspace-model.md`
- `airspace-zones.md`
- `corridors.md`
- `temporary-restrictions.md`
- `airspace-capacity.md`
- `slot-allocation.md`
- `airspace-reservation.md`
- `dynamic-airspace.md`
- `airspace-state-machine.md`
- `../../03-data/postgresql-postgis.md`
- `../../04-distributed-systems/state-reconciliation.md`