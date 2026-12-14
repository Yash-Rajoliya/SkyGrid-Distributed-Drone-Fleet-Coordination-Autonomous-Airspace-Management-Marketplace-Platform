
# Battery-Aware Routing

## 1. Purpose

Battery-aware routing evaluates whether a candidate trajectory is compatible with the drone's available energy, mission requirements, and approved reserve policy.

The calculation supports route selection and mission feasibility. It does not replace onboard battery protection or authoritative safety checks.

## 2. Inputs

- Battery state of charge.
- Battery health and age indicators.
- Battery temperature and operating condition.
- Drone and payload configuration.
- Expected route distance and duration.
- Climb, descent, hover, and maneuver estimates.
- Wind and weather assumptions.
- Required reserve policy.
- Charging or replacement availability.

Inputs must include timestamp, source, units, and validity information.

## 3. Energy Estimation

The planner estimates energy across route segments and operating phases.

Conceptually:

`Estimated mission energy = transit energy + maneuver energy + operational overhead`

The estimate should account for uncertainty and environmental effects where supported by the model.

The system must not present an estimate as a guaranteed remaining-flight capability.

## 4. Feasibility

A candidate route is evaluated against the approved energy reserve policy.

The result should distinguish:

- Feasible under the evaluated assumptions.
- Infeasible under the evaluated assumptions.
- Indeterminate because inputs or model confidence are insufficient.

Reserve thresholds must come from approved vehicle, operational, and jurisdictional policies. This document does not define universal numeric thresholds.

## 5. Route Optimization

Candidate routes may be compared using:

- Expected energy consumption.
- Energy uncertainty.
- Availability of approved charging points.
- Route duration.
- Weather exposure.
- Mission priority and constraints.

Energy minimization must not override mandatory safety or airspace constraints.

## 6. Runtime Changes

Battery telemetry may invalidate an earlier estimate.

When this occurs, the platform must trigger reassessment according to approved operational policy. Replanning must preserve mission state and reconcile any pending commands.

## 7. Outputs

- Estimated energy by segment.
- Total expected energy.
- Reserve assessment.
- Input freshness and model version.
- Uncertainty or confidence metadata.
- Feasibility and rejection reasons.

## 8. Testing

Test varying payloads, battery health, temperature, wind, route profiles, missing telemetry, and discrepancies between estimated and observed energy consumption.
