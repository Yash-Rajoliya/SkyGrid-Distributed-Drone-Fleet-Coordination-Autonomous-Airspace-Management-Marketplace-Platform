# Airspace Zones

## 1. Purpose

Airspace Zones represent geographic areas with specific operational classifications, permissions, prohibitions, or conditions.

## 2. Zone Attributes

A zone record includes zone ID, jurisdiction, geometry, altitude bounds, classification, effective interval, governing source, policy reference, version, and status.

## 3. Evaluation

For a proposed operation:
1. Resolve the route geometry and altitude envelope.
2. Determine the relevant zone versions and effective intervals.
3. Identify spatial and temporal intersections.
4. Apply zone-specific rules to the drone, mission, operating mode, and authorization context.
5. Produce a decision with conflict details and evidence references.

## 4. Zone Classification

The implementation should use a versioned classification vocabulary derived from the governing airspace authority and deployment jurisdiction. Avoid hardcoding one jurisdiction's classifications as universal rules.

## 5. Boundary Conditions

Define how the system handles boundary-touching geometry, altitude tolerances, coordinate precision, and time-window overlap. These rules must be deterministic and tested against the authoritative data model.

## 6. Changes

Zone updates are versioned and audited. Material changes trigger reassessment of affected reservations and active or planned missions. A prior approval does not automatically remain valid when its source data changes.

## 7. Acceptance Criteria

- Applicable zone versions are identifiable for every decision.
- Missing altitude or datum information does not silently pass validation.
- Conflict results identify the affected segment, interval, and rule where available.
- Cached zone data exposes its freshness and version.

## 8. Related Documents

- `airspace-model.md`
- `temporary-restrictions.md`
- `dynamic-airspace.md`