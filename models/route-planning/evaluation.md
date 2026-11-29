# Route Planning Evaluation Plan

## Status

Evaluation protocol only. No empirical results or trained model claims are
asserted in this specification.

## Training versus evaluation datasets

Version route requests, airspace snapshots, weather snapshots, traffic
snapshots, drone capability/envelope profiles, and expected constraints.
Separate datasets into distinct splits:

- **Training:** Model fitting or heuristic/cost-parameter estimation only.
- **Validation:** Candidate ranking, weight tuning, and threshold selection.
- **Evaluation:** Held-out benchmark used solely for final reporting.

Partition splits by mission, geographic/airspace corridor, and scenario
family. Do not evaluate on identical route geometries, shared scenario
instances, or near-duplicate snapshots used during training or tuning.

Record input digests, split boundaries, constraint versions, and scenario
seeds for every run.

## Standardized metrics

| Metric | Purpose | Reporting & Comparison |
|---|---|---|
| Feasible-route rate | Fraction of planning requests yielding a valid candidate | Report by scenario and constraint load |
| Hard-constraint violations | Count/rate of candidates violating mandatory constraints | Must be zero post-validation |
| Route distance & duration | Path length and flight time vs. feasible baseline | Report relative delta and sample count |
| Estimated energy | Predicted vs. simulated/observed energy consumption | Disclose model assumptions and error bounds |
| Planning & replanning latency | p50, p95, and p99 time for initial plan and replan | Measure under stated concurrency/load |
| Stability | Route variance under small, irrelevant input perturbations | Quantify perturbation magnitude and delta |
| Robustness | Behavior under stale, missing, noisy, or conflicting inputs | Compare against clean snapshot baseline |
| Resource usage | CPU, memory, and candidate evaluation count | Report peak and p95/p99 per request |

Report sample sizes and confidence intervals or spread across scenario
slices.

## Required scenarios

- Direct route blocked by a geofence or restricted zone
- Airspace reservation unavailable, rejected, or expired
- Weather deterioration or storm cell change after initial planning
- Traffic conflict discovered during planning or replanning
- Low battery or insufficient energy/range reserve
- Destination unreachable or infeasible under hard constraints
- Stale, missing, or contradictory input snapshots
- Region or dependency service unavailable
- Replanning after route invalidation or hazard trigger
- Duplicate or concurrent planning request
- High waypoint count or large candidate search space

## Mandatory invariants

- No candidate bypasses deterministic route and safety validation.
- No hard constraint (geofence, separation, reserve, policy) is silently
  relaxed or waived to force a candidate.
- Invalid, incomplete, or stale critical inputs cannot produce an
  execution-approved route.
- Changed airspace, weather, or hazard snapshots trigger revalidation where
  required.
- A route proposal cannot override active human takeover or emergency state.
- Planning retries or replays must not cause duplicate mission execution.

## Model and planner limitations

- No trained route-planning model weights or empirical benchmark numbers are
  provided in this repository specification.
- Heuristic or learned cost estimates do not replace deterministic geometry,
  terrain, geofence, weather, or separation verification.
- Simulated routes and energy estimates do not guarantee physical flight
  feasibility or regulatory approval.

## Proposed acceptance criteria

These are proposed pre-release gates, not measured achievements:

- Zero hard-constraint violations accepted across the validation boundary in
  the evaluation suite.
- 100% of stale or invalid critical-input scenarios are marked invalid,
  provisional, or rejected per policy.
- p99 planning and replanning latency are measured and compared against a
  documented workload target.
- Route distance, energy, and stability comparisons reference a clear
  feasible baseline and disclose trade-offs.
- Every test run records scenario name, seed, dataset/input digests, and
  code revision.

Passing simulated tests does not establish real-world flight safety or
zero failure probability.