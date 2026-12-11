# Separation Rules

## 1. Purpose

Separation Rules define how the platform evaluates whether planned or observed drone trajectories maintain the required spatial and temporal separation.

The applicable thresholds and methods must be supplied by approved operational policy and validated for the intended vehicles and environment.

## 2. Separation Dimensions

Evaluation may include:

- Horizontal distance.
- Vertical distance.
- Time to closest approach.
- Predicted trajectory intersection.
- Position and timing uncertainty.
- Vehicle maneuverability and response latency.
- Data age and observation quality.

A horizontal-distance check alone is not sufficient for a four-dimensional trajectory assessment.

## 3. Trajectory Inputs

Each trajectory must identify its coordinate reference, altitude datum, time basis, sampling or interpolation method, prediction horizon, uncertainty, source, and version.

Comparisons must normalize compatible units and references before calculating separation.

## 4. Evaluation Process

1. Select trajectories with overlapping space-time envelopes.
2. Validate trajectory freshness and quality.
3. Align both trajectories on a common time basis.
4. Compute predicted relative positions.
5. Evaluate horizontal and vertical separation.
6. Account for required uncertainty margins.
7. Compare results with the applicable rule set.
8. Classify violations and urgency.
9. Produce a reasoned assessment for conflict management and safety enforcement.

## 5. Uncertainty

If uncertainty prevents reliable classification, return an indeterminate or conservative result according to policy. Do not label a trajectory conflict-free merely because no sampled point showed an intersection.

## 6. Operational Response

A detected violation may require route replanning, timing adjustment, approved altitude change, holding, takeover, or emergency response. The permitted response depends on aircraft capability, airspace rules, and operating mode.

The conflict-resolution service proposes alternatives; mandatory safety gates evaluate them.

## 7. Continuous Monitoring

Reevaluate when relevant telemetry, trajectories, restrictions, or prediction inputs change. Planning-time separation is not a permanent guarantee.

## 8. Testing

Test crossing paths, converging paths, parallel traffic, vertical transitions, time-boundary conditions, high uncertainty, missing telemetry, and rapid trajectory changes.