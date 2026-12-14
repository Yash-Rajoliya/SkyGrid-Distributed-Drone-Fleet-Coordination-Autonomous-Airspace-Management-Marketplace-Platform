
# Local Route Planning

## 1. Purpose

Local planning refines a near-term route segment using current observations and short-horizon constraints.

It may respond to newly observed obstacles, local weather changes, telemetry deviations, or changes in the immediate operating environment.

## 2. Responsibilities

- Evaluate near-term trajectory feasibility.
- Incorporate validated local observations.
- Identify potential local conflicts.
- Generate candidate short-horizon adjustments.
- Preserve consistency with the active mission and route version.
- Return results for authoritative validation.

## 3. Inputs

- Current mission and route versions.
- Validated drone position and state.
- Sensor observations with provenance and freshness.
- Current airspace restrictions.
- Local weather and environmental information.
- Other known trajectories.
- Vehicle operating limits.

## 4. Planning Workflow

1. Receive a local planning trigger.
2. Validate observation freshness and source.
3. Resolve current mission and command state.
4. Generate candidate short-horizon trajectories.
5. Evaluate obstacle, airspace, and conflict constraints.
6. Evaluate vehicle and energy feasibility.
7. Return candidate route changes.
8. Submit candidates through the normal safety and mission validation process.

## 5. Stale or Missing Observations

A missing sensor observation does not prove that an obstacle or restriction is absent.

The local planner must expose uncertainty and follow approved fallback behavior. If the available information is insufficient, it should abstain rather than invent a safe trajectory.

## 6. Route Switching

A local replan does not automatically replace the active route.

The mission orchestrator must:

- Reconcile pending or ambiguous commands.
- Confirm mission ownership and fencing.
- Validate the candidate against current authoritative state.
- Preserve command sequence and audit history.
- Apply the approved route transition.

## 7. Outputs

- Candidate local trajectory.
- Observation provenance.
- Validity interval.
- Constraint evaluation results.
- Energy and timing estimates.
- Route version linkage.
- Feasibility or indeterminate status.

## 8. Testing

Test delayed observations, sensor dropouts, contradictory observations, moving obstacles, route deviation, and command races during replanning.
