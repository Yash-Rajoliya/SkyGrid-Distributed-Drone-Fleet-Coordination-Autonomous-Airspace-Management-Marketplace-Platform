
# Drone Assignment

## 1. Purpose

Drone assignment selects an eligible drone or set of drones for a mission based on mission requirements, vehicle capabilities, availability, location, battery state, and operational constraints.

The assignment optimizer proposes candidates. The authoritative mission and fleet services confirm eligibility and reserve resources.

## 2. Inputs

- Mission requirements and priority.
- Origin, destination, and operating window.
- Payload characteristics.
- Required drone capabilities.
- Drone registration and operational state.
- Current location and availability.
- Battery state and health.
- Existing reservations and assignments.
- Regional airspace and operating constraints.
- Required pilot or operator authorization.

## 3. Eligibility Filtering

The eligibility evaluator applies hard constraints before ranking candidates.

A candidate may be excluded when:

- Required capabilities are absent.
- The drone is suspended, quarantined, under maintenance, or otherwise unavailable.
- Battery feasibility cannot be established.
- Payload or environmental limits are not satisfied.
- The resource is already exclusively assigned.
- Required authorization or certification is unavailable.
- Relevant state is stale or indeterminate.

An optimizer must not treat a missing status as READY.

## 4. Candidate Ranking

Eligible candidates may be ranked using:

- Travel distance to mission origin.
- Expected mission duration.
- Energy consumption.
- Remaining battery reserve.
- Fleet workload.
- Payload and capability fit.
- Expected mission completion time.
- Geographic coverage impact.

Ranking weights and constraints must be versioned and explainable.

## 5. Assignment Workflow

1. Receive mission assignment request.
2. Resolve current mission and drone state.
3. Filter ineligible candidates.
4. Generate ranked candidate set.
5. Select a candidate or candidate group.
6. Request authoritative resource reservation.
7. Validate reservation and resource versions.
8. Persist assignment.
9. Publish assignment event.
10. Continue mission preparation and safety validation.

## 6. Concurrency and Double Assignment

Two concurrent requests must not successfully reserve the same exclusive drone for incompatible missions.

The authoritative reservation operation must use transaction-safe allocation, uniqueness constraints, or an equivalent concurrency-control mechanism.

An optimizer's cached view of availability is advisory.

## 7. Assignment Changes

Reassignment may be required when a drone becomes unavailable, a mission changes, or a better eligible candidate is selected.

Before changing an active assignment:

- Verify mission ownership.
- Reconcile in-flight commands and physical outcomes.
- Release or transfer reservations using authoritative workflows.
- Revalidate the replacement drone.
- Preserve the assignment history.

## 8. Outputs

- Selected drone and fleet references.
- Assignment decision and reason.
- Candidate ranking and rejected alternatives.
- Resource and reservation versions.
- Optimizer version.
- Feasibility status.
- Required follow-up validations.

## 9. Testing

Test concurrent assignment requests, stale availability, battery changes, maintenance transitions, reservation expiry, and reassignment during active mission execution.
