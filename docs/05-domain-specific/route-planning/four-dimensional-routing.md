
# Four-Dimensional Routing

## 1. Purpose

Four-dimensional routing evaluates a drone's trajectory across horizontal position, altitude, and time. It ensures that a route is evaluated as a time-dependent path rather than as a sequence of spatial coordinates alone.

## 2. Coordinate Model

A trajectory point is represented conceptually as:

`P = (latitude, longitude, altitude, time)`

The implementation must define:

- Coordinate reference system.
- Altitude datum and units.
- Timestamp format and time zone convention.
- Position and timing uncertainty.
- Interpolation semantics between waypoints.
- Validity interval of the underlying observations.

Coordinates and altitude values from different sources must not be combined without normalization and validation.

## 3. Trajectory Segments

A route consists of ordered segments connecting waypoints. Each segment includes:

- Start and end positions.
- Start and expected end times.
- Altitude profile.
- Expected speed profile.
- Applicable corridor and airspace references.
- Estimated energy consumption.
- Uncertainty bounds.
- Constraint versions used during evaluation.

A segment may be represented using straight-line interpolation, a motion model, or another approved trajectory representation.

## 4. Temporal Feasibility

The planner evaluates:

- Departure and arrival windows.
- Segment traversal duration.
- Time-dependent restrictions.
- Corridor availability.
- Reservation windows.
- Temporal separation from other trajectories.
- Data validity intervals.

A route that is spatially clear at one instant may still conflict with another trajectory at a later time.

## 5. Spatial and Altitude Feasibility

The route must be evaluated against:

- Airspace zone geometry.
- Geofences.
- Corridor boundaries.
- Temporary restrictions.
- Altitude limits and datum.
- Vehicle operating limits.
- Approved separation requirements.

Spatial overlap alone does not fully describe a conflict. Time and altitude must also be considered under the applicable policy.

## 6. Uncertainty

The planner should account for uncertainty in:

- Position observations.
- Wind and weather forecasts.
- Vehicle speed.
- Route traversal duration.
- Battery consumption.
- External airspace information.

The system must not represent uncertain estimates as exact physical guarantees.

Where uncertainty exceeds approved policy limits, the route should be rejected, held for reassessment, or marked indeterminate.

## 7. Conflict Evaluation

Two trajectories may be considered potentially conflicting when their spatial and temporal envelopes overlap under the applicable separation model.

The conflict engine evaluates:

- Relative position.
- Relative altitude.
- Time intervals.
- Uncertainty envelopes.
- Applicable separation policy.
- Priority and approved resolution rules.

The planner consumes conflict results; it must not invent its own safety authority.

## 8. Output

A four-dimensional route result contains:

- Ordered trajectory segments.
- Expected timing.
- Altitude profile and datum.
- Energy estimates.
- Constraint references.
- Uncertainty metadata.
- Conflict evaluation reference.
- Route version.

## 9. Safety Constraints

- No comparison across incompatible coordinate or altitude references.
- No approval based solely on a two-dimensional map.
- No use of expired airspace or weather assumptions without explicit policy handling.
- No automatic command generation from an unvalidated trajectory.
- No assumption that estimated arrival time proves actual arrival.

## 10. Testing

Test coordinate transformations, altitude conversions, temporal overlap, trajectory interpolation, uncertainty handling, stale data, and boundary conditions around restricted airspace.
