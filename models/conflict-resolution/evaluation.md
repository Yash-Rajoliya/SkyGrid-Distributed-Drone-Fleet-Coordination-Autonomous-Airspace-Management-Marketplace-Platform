# Conflict Resolution Evaluation Plan

## Status

Evaluation protocol only. No completed experiment results are asserted.

## Dataset design

Include nominal traffic, dense traffic, intersecting routes, crossing altitude
bands, telemetry delays, position uncertainty, communication loss, and changing
airspace constraints.

Split evaluation data by scenario family and time. Preserve scenario seeds
and route/track inputs for reproducibility.

## Metrics

| Metric | Description |
|---|---|
| Conflict recall | Fraction of labeled conflicts detected |
| Conflict precision | Fraction of alerts corresponding to labeled conflicts |
| Time-to-alert | Time between detectable conflict state and alert |
| Resolution feasibility | Fraction of proposals satisfying hard constraints |
| Residual separation | Minimum predicted separation after a candidate |
| Alert stability | Repeated-alert and alert-flapping behavior |
| Uncertainty calibration | Agreement between uncertainty and observed errors |
| Runtime | p50/p95/p99 under increasing track counts |

Report metrics by traffic density, region, drone profile, telemetry age,
and uncertainty band. Include false negatives and their scenario details.

## Required tests

- Crossing routes with different arrival times
- Converging routes at similar altitudes
- Vertical separation with horizontal proximity
- Horizontal proximity with safe vertical separation
- Stale telemetry and missing tracks
- Position uncertainty near the decision threshold
- Multiple simultaneous conflicts
- Route update during conflict processing
- Human takeover during a proposed resolution
- Emergency event during a pending proposal
- Duplicate and out-of-order telemetry
- Dense regional traffic and degraded service

## Mandatory invariants

- Uncertain data cannot be silently classified as safe.
- A proposed resolution is independently validated before use.
- Hard separation requirements cannot be traded away for optimization gains.
- The model cannot sign or dispatch commands.
- Emergency and takeover state must be rechecked before execution.
- All conflict inputs, outputs, and policy decisions are auditable.

## Proposed release gates

- Zero invalid resolution candidates accepted by the deterministic validator
  in the evaluation suite.
- Conflict recall and false-negative results reported for every required
  scenario family.
- p99 runtime benchmarked against a stated maximum track count.
- Reproducible results with stored seeds and input digests.
- Independent review of failure cases before any rollout.

Simulation results are not proof of safe physical separation or regulatory
compliance.