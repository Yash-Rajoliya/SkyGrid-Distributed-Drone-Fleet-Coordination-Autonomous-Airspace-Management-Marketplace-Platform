# Fleet Management

## 1. Purpose

Fleet Management maintains the authoritative operational representation of drone fleets and their constituent aircraft. It provides registration, identity association, membership management, capability discovery, health evaluation, and capacity reporting to mission planning and orchestration.

Fleet Management describes what drones are registered, how they are grouped, and whether they are eligible for consideration. It does not independently authorize a flight or issue physical commands.

## 2. Responsibilities

- Register drones and associate them with an owning organization.
- Maintain stable drone identities and lifecycle state.
- Maintain fleet records and time-bounded membership relationships.
- Record declared hardware, software, payload, and operational capabilities.
- Aggregate telemetry-derived health into an operational eligibility view.
- Calculate fleet capacity from available, compatible, and policy-eligible drones.
- Publish lifecycle, membership, capability, and health-change events.
- Maintain an auditable history of administrative changes.
- Expose fleet discovery APIs with tenant and region boundaries.

## 3. Non-Responsibilities

Fleet Management does not:
- Approve airspace access.
- Replace pilot certification or assignment validation.
- Guarantee that a drone is physically reachable because its registry record is active.
- Perform final route conflict checks.
- Bypass the Safety Authority.
- Treat AI-generated recommendations as authorization.

## 4. Domain Entities

| Entity | Responsibility |
|---|---|
| Organization | Owns or operates drones and fleets |
| Drone | Stable identity and current lifecycle state |
| DroneCapabilityProfile | Declared and verified capabilities |
| Fleet | Named operational grouping |
| FleetMembership | Time-bounded relationship between a drone and fleet |
| FleetHealthSnapshot | Derived view of freshness, faults, and readiness |
| FleetCapacitySnapshot | Derived estimate of eligible capacity |
| DroneLifecycleEvent | Durable record of lifecycle changes |

## 5. Ownership and Persistence

The owning regional cell is the authoritative writer for operational drone and fleet state. The organization-to-region directory supports routing but is not a second writer for fleet records.

PostgreSQL stores authoritative registration, membership, and lifecycle data. PostGIS supports spatial attributes where appropriate. Redis may hold short-lived discovery and health projections. Kafka distributes committed domain events. Historical telemetry and audit evidence follow the data architecture and retention policies.

Derived health and capacity snapshots must be identifiable as projections, with calculation time, source freshness, and version information.

## 6. Registration and Identity

Registration verifies the caller's authorization, organization ownership, required metadata, identity uniqueness, and supported device credentials. Device authentication material is handled by the designated identity and credential-management components rather than exposed in fleet APIs.

Registration does not mean the drone is flight-ready. A newly registered drone remains in a non-operational state until required verification, capability checks, and readiness criteria are satisfied.

## 7. Membership

Membership records have explicit activation and termination times and an audit trail. A drone's fleet assignment does not change the drone's identity or owning organization. The domain must define whether a drone may belong to multiple fleets concurrently and how conflicting operational assignments are prevented.

Mission assignment is separate from fleet membership. A fleet can contain a drone that is currently unavailable, under maintenance, or assigned elsewhere.

## 8. Health and Capacity

Health combines:
- Telemetry freshness and communication status.
- Device-reported faults and diagnostic state.
- Battery and energy reserve information.
- Maintenance and inspection status.
- Firmware and capability compatibility.
- Current assignment and operational restrictions.

Capacity is a time-dependent, policy-filtered estimate, not a simple count of registered drones. A drone is eligible only when its capabilities, health, assignment status, energy reserve, authorization, and the mission's constraints are compatible.

## 9. Integration Events

Representative events include:
- `drone.registered`
- `drone.identity_verified`
- `drone.lifecycle_changed`
- `drone.capabilities_updated`
- `fleet.created`
- `fleet.membership_changed`
- `drone.health_changed`
- `fleet.capacity_recomputed`

Events carry an event ID, entity ID, schema version, region, aggregate version, occurrence time, and correlation metadata. Events are published through an outbox-backed integration path and consumed idempotently.

## 10. Security and Audit

All mutations require authenticated, authorized actors or service identities. Organization and regional boundaries are enforced at the service layer and database access boundary. Administrative changes record actor, reason, timestamp, prior state, new state, and correlation ID.

## 11. Operational Metrics

Monitor registration failures, duplicate identity attempts, lifecycle transition rejections, stale health snapshots, membership conflicts, capacity recomputation delay, event lag, and API latency.

## 12. Acceptance Criteria

- Drone identity is unique within the defined global or issuer-scoped namespace.
- Invalid lifecycle transitions are rejected.
- Fleet membership history is auditable.
- Stale telemetry cannot silently produce a healthy status.
- Capacity responses expose freshness and eligibility assumptions.
- Mission and command services independently revalidate safety-critical conditions.

## 13. Related Documents

- `drone-lifecycle.md`
- `drone-capabilities.md`
- `fleet-membership.md`
- `fleet-health.md`
- `fleet-capacity.md`
- `drone-identity.md`
- `fleet-state-machine.md`
- `../../../03-data/data-consistency-boundaries.md`