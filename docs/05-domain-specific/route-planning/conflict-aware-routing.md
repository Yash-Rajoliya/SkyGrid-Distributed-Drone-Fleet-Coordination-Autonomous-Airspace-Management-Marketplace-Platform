
# Conflict-Aware Routing

## 1. Purpose

Conflict-aware routing evaluates candidate trajectories against other known or reserved trajectories and applicable separation policies.

It consumes conflict analysis results and generates alternative route candidates where conflicts can be mitigated.

## 2. Conflict Inputs

- Candidate four-dimensional trajectory.
- Existing mission trajectories.
- Approved reservations and corridor usage.
- Airspace restrictions.
- Position and trajectory uncertainty.
- Vehicle capabilities.
- Mission priority and approved policy.

## 3. Conflict Types

Potential conflicts include:

- Spatial trajectory overlap.
- Temporal overlap.
- Altitude overlap.
- Corridor capacity contention.
- Geofence or restricted-zone intersection.
- Uncertainty-envelope overlap.
- Conflicting reservation state.

Classification and severity are determined by the conflict-management domain.

## 4. Routing Strategy

The planner may generate alternatives through:

- Spatial detours.
- Timing adjustments.
- Approved altitude changes.
- Alternative corridors.
- Mission rescheduling.
- Resource reassignment.

Every alternative must be checked against authoritative airspace and vehicle constraints.

## 5. Priority and Resolution

Priority resolution follows approved policy. The route planner must not independently preempt another mission or modify authoritative reservations.

A candidate resolution is not complete until the conflict engine and relevant authoritative services confirm the updated state.

## 6. Indeterminate Conflicts

If trajectories, reservations, or position data are stale or incomplete, the system must not assume the absence of a conflict.

An indeterminate result may require holding the mission, requesting updated data, or escalating.

## 7. Outputs

- Conflict references.
- Affected trajectory segments.
- Candidate mitigations.
- Policy and data versions.
- Feasibility and residual-conflict status.

## 8. Testing

Test simultaneous planning requests, conflicting reservations, uncertain positions, time-window boundaries, and changes to existing trajectories.
