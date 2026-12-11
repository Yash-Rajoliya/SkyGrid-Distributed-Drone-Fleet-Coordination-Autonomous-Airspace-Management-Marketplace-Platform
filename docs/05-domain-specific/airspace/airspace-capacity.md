# Airspace Capacity

## 1. Purpose

Airspace Capacity estimates the operational demand that a spatial and temporal resource can support under its applicable allocation and separation rules.

## 2. Capacity Dimensions

Capacity may depend on:
- Corridor or zone geometry.
- Time interval and slot granularity.
- Direction and sequencing rules.
- Required separation and conflict constraints.
- Vehicle performance and operating characteristics.
- Temporary restrictions and active reservations.
- Environmental or operational limits.
- Jurisdictional policy and data freshness.

Capacity values are policy-dependent. They must not be presented as universal physical limits without an approved model and supporting validation.

## 3. Capacity Snapshot

A snapshot records the resource, evaluation window, applicable data versions, current reservations, calculation time, policy version, available capacity, and exclusion or saturation reasons.

## 4. Calculation Workflow

1. Resolve the spatial and temporal resource.
2. Load current zone, corridor, restriction, and reservation data.
3. Apply deterministic resource and separation constraints.
4. Account for existing commitments and configured headroom.
5. Calculate available capacity for the requested window.
6. Persist or cache the versioned result.
7. Revalidate and reserve capacity atomically when an allocation is requested.

## 5. Concurrency

A capacity query is advisory. Reservation transactions must prevent concurrent callers from consuming the same protected capacity. Use an authoritative allocation record, database constraints, or another explicitly defined serialization mechanism.

## 6. Dynamic Recalculation

Recompute after material restriction, corridor, policy, or reservation changes. Snapshots must expose freshness and source versions. A stale capacity snapshot cannot authorize a flight.

## 7. Acceptance Criteria

- Calculation inputs and policy versions are traceable.
- Over-allocation is prevented at the authoritative reservation boundary.
- Uncertain or stale constraints produce conservative results.
- Capacity changes trigger affected-plan reassessment.

## 8. Related Documents

- `slot-allocation.md`
- `airspace-reservation.md`
- `corridors.md`
- `dynamic-airspace.md`