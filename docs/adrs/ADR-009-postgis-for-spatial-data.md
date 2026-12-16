
# ADR-009: PostGIS for Spatial Data

- **Status:** Accepted
- **Decision type:** Geospatial persistence and querying

## Context

The platform manages airspace zones, corridors, geofences, drone and mission locations, candidate routes, reservations, and spatial conflicts. These records require spatial predicates combined with temporal, authorization, and domain constraints.

## Decision

Use PostGIS with PostgreSQL for authoritative spatial data and spatial queries that fit the transactional control-plane model.

Spatial records must define coordinate reference system, geometry type, altitude semantics where applicable, source provenance, validity interval, version, and jurisdictional scope.

Use spatial indexes and query plans appropriate to workload. Route feasibility and conflict evaluation must combine geometry with time, altitude, freshness, restrictions, and approved separation rules. A spatial match alone does not establish that flight is authorized.

## Alternatives Considered

1. **Store coordinates as plain fields:** Simple but provides weaker spatial-query ergonomics and increases custom geometry logic.
2. **Use a separate spatial database:** May fit specialized workloads but adds consistency and operational complexity.
3. **Perform all geometry checks in application code:** Can work for limited datasets but risks duplicated logic and inefficient candidate filtering.

## Consequences

### Positive

- Combines relational integrity with geospatial types and indexing.
- Supports spatial filtering alongside temporal and domain predicates.
- Keeps authoritative geometry and related metadata within a consistent data model.

### Negative and Risks

- Spatial queries need careful performance testing.
- Invalid geometry or incorrect coordinate reference systems can produce unsafe results.
- Geometry validity does not establish source authenticity or current applicability.
- Complex four-dimensional route and conflict analysis may require specialized services beyond database predicates.

## Safety Constraints

- Validate input geometry and coordinate reference systems.
- Preserve source provenance and effective-time semantics.
- Treat stale or ambiguous restrictions conservatively according to approved policy.
- Revalidate the current airspace version before safety-sensitive execution.
- Keep final safety authorization in the deterministic safety pipeline.

## Validation Criteria

- Geometry validation and coordinate handling are tested.
- Spatial query plans are benchmarked using representative datasets.
- Temporal validity, altitude semantics, and version changes are covered by tests.
- Stale, missing, or conflicting airspace data cannot silently yield approval.

## Review Triggers

Reassess if spatial volume, latency, geometry complexity, or regulatory requirements outgrow the selected approach.

## Related Decisions

- ADR-003: PostgreSQL for Control-Plane State
- ADR-008: Regional-Cell Architecture
