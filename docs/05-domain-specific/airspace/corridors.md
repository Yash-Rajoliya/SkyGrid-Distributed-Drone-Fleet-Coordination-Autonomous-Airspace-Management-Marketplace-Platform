# Corridors

## 1. Purpose

Corridors define bounded spatial and temporal paths or volumes that may be used for eligible operations. They are planning resources and do not, by themselves, guarantee safe passage.

## 2. Corridor Record

A corridor should include:
- Stable corridor ID and jurisdiction.
- Centerline or bounded geometry.
- Width and vertical envelope, where applicable.
- Directional or sequencing constraints.
- Validity interval and operating schedule.
- Capacity and separation policy references.
- Version, source, and current status.

## 3. Lifecycle

A corridor may be drafted, reviewed, published, active, restricted, suspended, or retired. Only corridors in an applicable approved state may be considered for allocation.

## 4. Route Evaluation

Planning checks the proposed route against corridor geometry, altitude bounds, effective time, drone capabilities, directionality, restrictions, and current capacity. A corridor match does not replace four-dimensional conflict detection.

## 5. Capacity and Reservation

If a corridor uses slot-based or rate-limited allocation, reserve the required interval through the authoritative allocation workflow. Prevent conflicting reservations using the defined resource key and time-window semantics.

## 6. Dynamic Changes

A corridor may be restricted or suspended while missions are planned or active. Reassess affected missions and apply the approved contingency process. Never assume an already dispatched command can be safely recalled without checking its actual state.

## 7. Acceptance Criteria

- Geometry, direction, altitude, and schedule are versioned.
- Capacity rules are explicit and deterministic.
- Corridor changes trigger reassessment of affected operations.
- Historical decisions can identify the corridor version used.

## 8. Related Documents

- `airspace-capacity.md`
- `slot-allocation.md`
- `dynamic-airspace.md`