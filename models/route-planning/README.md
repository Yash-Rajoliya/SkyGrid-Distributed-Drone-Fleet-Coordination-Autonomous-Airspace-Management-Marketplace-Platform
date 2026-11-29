# Route Planning and Candidate Ranking

## Purpose

Generate or rank candidate routes for mission planning. Route planning is a
decision-support function; every candidate must be independently validated
before it can be approved or executed.

## Inputs

- Start and destination
- Waypoints and mission constraints
- Airspace restrictions and reservations
- Geofence and altitude constraints
- Weather observations and forecast uncertainty
- Drone speed, range, payload, and battery state
- Separation requirements and known traffic
- Region, policy version, and planning timestamp

Input schemas must be versioned. Missing critical constraints must cause
planning to fail or request additional information rather than assume safety.

## Outputs

- Candidate route identifier
- Ordered waypoint list
- Estimated distance and duration
- Estimated energy consumption
- Constraint and reservation references
- Planning algorithm/model version
- Cost breakdown and uncertainty
- Validation status and reason codes

A candidate is not a flight authorization.

## Planning objectives

The planner may optimize a weighted objective over:

- Route distance and estimated energy
- Mission duration
- Weather exposure
- Airspace availability
- Traffic separation
- Operational cost and regional capacity

Hard safety constraints must not be converted into soft penalties that the
optimizer can trade away for a shorter or cheaper route.

## Processing pipeline

1. Validate request and drone capabilities.
2. Load versioned airspace, weather, and traffic snapshots.
3. Generate feasible candidates.
4. Rank candidates by declared objectives.
5. Pass candidates to deterministic route and safety validation.
6. Recheck time-sensitive constraints before reservation and execution.
7. Persist selected candidate, inputs, versions, and validation evidence.

## Degraded behavior

If required airspace, weather, traffic, or telemetry inputs are stale or
unavailable, mark the result invalid or provisional. Do not present a
provisional route as cleared for execution.

## Limitations

This repository contains a design contract, not a trained planning model,
certified optimizer, or operationally validated routing engine.