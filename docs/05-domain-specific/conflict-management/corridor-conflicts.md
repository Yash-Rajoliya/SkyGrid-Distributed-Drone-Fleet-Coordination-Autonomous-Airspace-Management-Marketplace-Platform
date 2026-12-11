# Corridor Conflicts

## 1. Purpose

Corridor Conflict Management detects and resolves incompatible use of shared airspace corridors, junctions, entry and exit regions, and time-dependent capacity.

## 2. Conflict Conditions

Potential conflicts include:

- Overlapping occupancy windows beyond permitted capacity.
- Opposing or incompatible traffic flows.
- Unsafe convergence near corridor junctions.
- Incompatible entry or exit timing.
- Reservation overlap.
- Changed restrictions invalidating a corridor commitment.
- Uncertain occupancy caused by stale trajectory data.

## 3. Corridor Data

A corridor record must identify geometry, directionality, altitude profile, capacity model, effective interval, eligible vehicle classes, source authority, and version.

Reservations identify the corridor version, allocated interval or capacity, mission, and lifecycle state.

## 4. Detection

1. Resolve the authoritative corridor definition.
2. Select trajectories and reservations that overlap in space and time.
3. Validate their versions and occupancy estimates.
4. Compare simultaneous use against the corridor's capacity and separation rules.
5. Evaluate junction and transition compatibility.
6. Publish a versioned conflict assessment.

## 5. Resolution

Possible actions include assigning another valid time slot, selecting an alternate corridor, changing a permitted route segment, or delaying an unstarted mission.

Any capacity allocation must be committed by the authoritative reservation service. A planning-time availability response is not a reservation.

## 6. Active Missions

For active traffic, route changes require safety evaluation, ownership validation, and command reconciliation. The service must not cancel a reservation and assume the physical drone immediately left the corridor.

## 7. Dynamic Restrictions

A restriction update triggers impact analysis against existing reservations and active routes. Affected missions are reassessed under the relevant safety and emergency policies.

## 8. Metrics and Testing

Measure corridor utilization, over-capacity detection, reservation conflicts, junction conflict frequency, resolution latency, and false or stale occupancy estimates.

Test simultaneous reservations, boundary-time overlap, directionality, capacity changes, and regional handoffs.