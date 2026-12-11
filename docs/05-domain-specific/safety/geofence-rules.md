# Geofence Rules

## 1. Purpose

Geofence Rules constrain drone operations to approved geographic and altitude volumes and prevent routes or commands from violating prohibited or restricted regions.

## 2. Geofence Model

A geofence should include:

- Stable identifier and version.
- Geometry and coordinate reference system.
- Horizontal and vertical boundaries.
- Altitude reference datum.
- Jurisdiction and authority.
- Effective start and end times.
- Restriction type and applicable operations.
- Source provenance and validation status.
- Publication time and freshness limits.

## 3. Types

The platform may represent prohibited areas, restricted areas, approved operating volumes, temporary restrictions, and mission-specific boundaries. The semantics of each type must be explicit and jurisdiction-aware.

## 4. Validation

1. Resolve the authoritative geofence set for the route's region and time.
2. Normalize geometry and coordinate references.
3. Validate geometry integrity and effective times.
4. Evaluate the entire route trajectory, not just its waypoints.
5. Check altitude applicability.
6. Account for required boundary and uncertainty margins.
7. Reject or mark indeterminate any candidate that cannot be reliably evaluated.
8. Record the geofence versions used.

## 5. Boundary Semantics

The policy must define whether boundary contact is permitted, prohibited, or subject to a margin. Geometry libraries and coordinate transformations must be tested for precision and edge cases.

## 6. Dynamic Restrictions

When a geofence changes, identify affected planned and active routes. Candidate routes must be reevaluated. Active operations follow mission reconciliation and the applicable safety response; they must not receive an unreviewed route replacement.

## 7. Failures

If required geofence data is missing, stale, invalid, or contradictory, apply the configured conservative policy. Do not treat unavailable restriction data as proof that an area is unrestricted.

## 8. Testing and Audit

Test polygon boundaries, holes, altitude bands, time-window transitions, overlapping zones, invalid geometry, coordinate transformations, and cross-region boundaries. Record source versions and evaluation outcomes.