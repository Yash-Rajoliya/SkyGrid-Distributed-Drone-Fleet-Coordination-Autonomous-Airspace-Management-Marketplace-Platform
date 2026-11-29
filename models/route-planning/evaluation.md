# Route Planning Evaluation Plan

## Status

Evaluation protocol only. No empirical results are claimed.

## Dataset protocol

Version route requests, airspace snapshots, weather snapshots, traffic
snapshots, drone capability profiles, and expected constraints. Separate
training, validation, and final evaluation by mission and scenario family.

Avoid evaluating against the same route geometry or near-duplicate scenario
used to tune the model.

## Metrics

| Metric | Purpose |
|---|---|
| Feasible-route rate | Fraction of requests with a valid candidate |
| Hard-constraint violations | Number of candidates violating mandatory constraints |
| Route distance | Compare distance with feasible baselines |
| Estimated energy | Compare predicted and observed/simulated consumption |
| Planning latency | p50, p95, and p99 |
| Replanning latency | Time to generate a replacement candidate |
| Stability | Route changes under small, irrelevant input perturbations |
| Robustness | Behavior under stale or missing input data |
| Resource usage | CPU, memory, and candidate count |

## Required scenarios

- Direct route blocked by a geofence
- Airspace reservation unavailable
- Weather changes after initial planning
- Traffic conflict discovered during planning
- Low battery or insufficient range
- Destination unreachable under current constraints
- Stale or contradictory input snapshots
- Region service unavailable
- Replanning after route invalidation
- Duplicate planning request
- Large candidate search space

## Mandatory invariants

- No candidate bypasses deterministic safety validation.
- No hard constraint is silently relaxed to obtain a result.
- Invalid or stale critical inputs cannot produce an execution-approved route.
- A changed airspace or weather snapshot triggers revalidation where required.
- A route proposal cannot override takeover or emergency state.
- Planning retries must not create duplicate mission execution.

## Proposed acceptance criteria

- Zero hard-constraint violations accepted by the validation boundary in the
  test suite.
- 100% of stale-input scenarios are marked invalid or provisional.
- p99 planning latency is measured against a documented workload and target.
- Route-quality comparisons use a feasible baseline and disclose trade-offs.
- Every test result records scenario, seed, input digests, and code revision.

These are proposed gates, not measured achievements. Passing simulated tests
does not establish the safety of a physical flight.