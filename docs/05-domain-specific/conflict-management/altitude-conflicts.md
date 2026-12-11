# Altitude Conflicts

## 1. Purpose

Altitude Conflict Management identifies incompatible vertical profiles and altitude-dependent airspace usage among drones or missions.

## 2. Inputs

- Versioned 4D trajectories.
- Altitude values, units, and reference datums.
- Vertical uncertainty and sensor quality.
- Applicable vertical separation rules.
- Airspace and corridor vertical limits.
- Vehicle climb and descent capabilities.
- Planned timing and predicted position.

## 3. Normalization

Before comparing altitude profiles, normalize units and reference datums using validated transformations. An altitude expressed in one reference must not be compared directly with an incompatible reference.

## 4. Detection Workflow

1. Identify trajectories that overlap in horizontal space and time.
2. Normalize vertical references.
3. Evaluate altitude profiles over the overlapping interval.
4. Estimate vertical and horizontal separation.
5. Account for uncertainty and vehicle response limits.
6. Compare against applicable policy.
7. Classify the conflict and publish affected segments.

## 5. Resolution Options

When permitted, the resolver may consider a different altitude profile, timing adjustment, corridor alternative, or another approved route change.

A vertical change is not automatically safe: it may intersect another trajectory, violate a geofence, or exceed vehicle capability.

## 6. Safety Gate

Every proposed vertical adjustment must pass altitude, airspace, separation, energy, and vehicle-capability checks. The command pipeline must bind the resulting command to the approved route and mission versions.

## 7. Uncertainty

If datum mismatch, missing altitude telemetry, or excessive uncertainty prevents a reliable assessment, return an indeterminate result and apply the configured conservative response.

## 8. Metrics and Testing

Track vertical conflict detection latency, datum-related failures, conflicts after activation, and mitigation outcomes. Test crossing climbs, descents, altitude boundaries, time-aligned crossings, and inconsistent sensor references.