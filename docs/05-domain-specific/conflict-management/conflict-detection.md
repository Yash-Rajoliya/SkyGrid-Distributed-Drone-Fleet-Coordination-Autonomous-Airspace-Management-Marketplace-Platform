# Conflict Detection

## 1. Purpose

Conflict Detection identifies actual or predicted incompatibilities among drone trajectories, airspace usage, corridor reservations, and operational constraints.

It supplies evidence and classifications to the conflict-resolution and safety domains. Detection alone does not authorize a maneuver or guarantee that the remaining operation is conflict-free.

## 2. Conflict Categories

The platform may detect:

- Predicted trajectory convergence.
- Horizontal or vertical separation violations.
- Corridor or slot occupancy overlap.
- Route intersection during overlapping time intervals.
- Airspace or geofence incompatibility.
- Altitude-profile incompatibility.
- Resource reservation conflicts.
- Uncertain or stale traffic state that prevents reliable assessment.

## 3. Inputs

Inputs include versioned planned trajectories, telemetry-derived state estimates, vehicle capabilities, uncertainty bounds, corridor reservations, airspace restrictions, and applicable separation policies.

Each input must identify its source, timestamp, coordinate reference, altitude datum where relevant, and validity.

## 4. Detection Pipeline

1. Ingest a route, trajectory update, or relevant state change.
2. Validate identity, version, timing, and data quality.
3. Select potentially interacting trajectories using spatial and temporal indexes.
4. Align candidate trajectories on a common time basis.
5. Evaluate predicted relative positions and separation.
6. Account for uncertainty and prediction horizon.
7. Classify the detected condition.
8. Publish a versioned conflict assessment.
9. Trigger resolution, monitoring, or escalation as required.

## 5. Candidate Selection

Spatial indexes, regional partitions, and time windows reduce the number of trajectory pairs evaluated. Index results are candidate filters, not proof that unselected trajectories can never interact. The detection algorithm must account for its defined search envelope and prediction horizon.

## 6. Data Freshness and Uncertainty

A missing trajectory or stale telemetry may make conflict status indeterminate. The service must not equate absence of evidence with evidence of safe separation.

The response to degraded visibility is determined by safety policy and operational context.

## 7. Conflict Assessment Contract

Each assessment should include:

- Conflict ID and assessment version.
- Involved mission, drone, route, and trajectory versions.
- Detection time and prediction horizon.
- Closest-approach estimate and uncertainty, where available.
- Applicable rule-set version.
- Classification and severity.
- Affected time interval and route segments.
- Input provenance and freshness.
- Recommended response category.
- Assessment validity and supersession status.

## 8. Distributed Detection

Regional services detect conflicts within their authoritative scope. Cross-region trajectories require explicit exchange of versioned trajectory summaries and boundary coordination.

A regional timeout must not be interpreted as confirmation that no conflict exists.

## 9. Performance and Observability

Track detection latency, trajectory pairs evaluated, conflict rate, indeterminate assessments, false-positive investigations, conflicts discovered after activation, and time to resolution.

## 10. Acceptance Criteria

- Detection results are reproducible from retained inputs.
- Stale and uncertain data are explicitly represented.
- Assessment versions prevent stale results from silently replacing newer ones.
- Conflict resolution and safety enforcement remain separate.
- Cross-region handoffs and simultaneous trajectory updates are tested.