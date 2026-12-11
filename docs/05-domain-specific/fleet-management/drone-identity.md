# Fleet Capacity

## 1. Purpose

Fleet Capacity estimates how much eligible operational work a fleet can support during a time window. It is a derived, time-dependent view used by mission planning, scheduling, and marketplace workflows.

## 2. Capacity Is Not Inventory

The number of registered drones is not equivalent to usable capacity. Capacity depends on:
- Lifecycle and health eligibility.
- Capability and payload compatibility.
- Current mission commitments.
- Energy reserve and turnaround time.
- Maintenance schedules.
- Pilot requirements where applicable.
- Airspace and route feasibility.
- Weather and other applicable operating restrictions.
- Tenant quotas and policy limits.
- The time window and mission duration.

## 3. Capacity Output

A capacity snapshot should include:
- Fleet and region IDs.
- Evaluation time and target time window.
- Eligible drone count and excluded count.
- Exclusion reasons by category.
- Capability filters and policy version.
- Current assignments and known commitments.
- Freshness and confidence indicators.
- Snapshot version or source watermark.

## 4. Evaluation Workflow

1. Resolve the requested fleet and time window.
2. Load authoritative fleet membership and drone lifecycle data.
3. Filter by capabilities and current restrictions.
4. Incorporate health freshness and maintenance windows.
5. Account for active assignments and reservations.
6. Apply mission-specific energy, route, pilot, and airspace constraints where known.
7. Produce a versioned estimate with exclusions.
8. Publish or cache the snapshot for discovery.
9. Revalidate before committing an assignment.

## 5. Capacity Reservations

A capacity estimate is advisory until capacity is reserved through an authoritative workflow. Reservation or mission assignment must use concurrency control to prevent two planners from allocating the same drone or incompatible time window.

## 6. Staleness and Recalculation

Recompute on material events such as assignment changes, maintenance updates, lifecycle transitions, capability changes, and significant health changes. Apply bounded cache TTLs and expose the snapshot age.

## 7. Acceptance Criteria

- Excluded capacity has explainable reasons.
- Concurrent reservations cannot over-allocate protected resources.
- Stale snapshots are not accepted as final authorization.
- Capacity calculations are deterministic for the same versioned inputs and policy.
- Final mission planning independently checks airspace and safety.

## 8. Related Documents

- `fleet-membership.md`
- `fleet-health.md`
- `../airspace/airspace-capacity.md`
- `../airspace/slot-allocation.md`