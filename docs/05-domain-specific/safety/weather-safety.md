# Weather Safety

## 1. Purpose

Weather Safety evaluates whether observed and forecast environmental conditions are compatible with the vehicle, route, mission, and operating policy.

## 2. Weather Data Contract

Weather inputs should identify source, observation or forecast time, validity interval, spatial and altitude coverage, units, resolution, uncertainty, and update status.

## 3. Applicable Conditions

Depending on vehicle and operation, policy may evaluate wind, gusts, precipitation, visibility, temperature, icing risk, turbulence, or other environmental hazards.

Numeric limits must come from approved vehicle and operational policy, not undocumented defaults.

## 4. Evaluation

1. Resolve weather coverage along the planned space-time trajectory.
2. Validate source freshness and units.
3. Compare expected conditions with approved operating limits.
4. Account for uncertainty and gaps in coverage.
5. Reject infeasible candidates or return an indeterminate result.
6. Record data references, model versions, and rule outcomes.

## 5. In-Flight Updates

When new observations or forecasts materially affect a route, reevaluate affected segments and recovery options. Replanning must be coordinated with mission and command reconciliation.

## 6. Missing or Conflicting Data

Apply source-specific trust and freshness policies. If the safety assessment cannot establish that conditions are acceptable, do not infer that conditions are safe.

## 7. Weather-Aware Optimization

The route planner may rank feasible candidates by expected energy, delay, or exposure. Optimization must not override hard weather constraints.

## 8. Testing and Metrics

Test stale forecasts, missing spatial coverage, conflicting sources, unit conversion, sudden changes, and forecast uncertainty. Monitor data freshness, weather-related rejections, replanning, and prediction error.