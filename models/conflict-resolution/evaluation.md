# Conflict Resolution Evaluation Plan

## Status

Evaluation protocol only. No completed experiment results or trained model
claims are asserted in this specification.

## Training versus evaluation datasets

Construct datasets covering nominal traffic, dense multi-drone traffic,
intersecting trajectories, crossing altitude bands, telemetry delays,
position uncertainty, communication/link loss, and dynamic airspace
constraints.

Maintain strict separation across splits:

- **Training:** Fitting or parameter estimation on training traffic sets.
- **Validation:** Threshold tuning, alert-debounce tuning, and candidate
  filtering selection.
- **Evaluation:** Held-out evaluation set used only for final reporting.

Split by scenario family, traffic encounter geometry, and time window;
preserve scenario seeds, track snapshots, and dataset digests for exact
reproducibility.

## Standardized metrics

| Metric | Definition & Purpose | Reporting Slices |
|---|---|---|
| Conflict recall & FNR | Fraction of labeled conflicts detected; false-negative rate | Report overall and per scenario/severity |
| Conflict precision | Fraction of generated alerts matching true/labeled conflicts | Report with false-alert rate and $n$ |
| Time-to-alert | Lead time from conflict onset/threshold entry to alert | Report p50, p95, p99 and missed alerts |
| Resolution feasibility | Fraction of proposed resolutions passing hard constraints | Must be verified by deterministic rules |
| Residual separation | Minimum horizontal/vertical separation after candidate | Report worst-case and percentile margins |
| Alert stability | Repeated-alert and alert-flapping rate under noisy tracks | Measure across boundary/jitter cases |
| Uncertainty calibration | Alignment between reported uncertainty and observed errors | Include Brier / calibration summary |
| Runtime | p50, p95, p99 processing latency and throughput | Report across track counts and load |

Report sample sizes and confidence intervals or bounds, highlighting all
false negatives and missed/late alerts.

## Required tests

- Crossing routes with varying arrival times and speeds
- Converging routes at similar or overlapping altitudes
- Vertical separation with close horizontal proximity
- Horizontal proximity with safe vertical separation
- Stale telemetry, delayed updates, and missing/dropped tracks
- Position and velocity uncertainty near separation thresholds
- Multiple simultaneous conflicts in shared airspace
- Mission or route update during active conflict processing
- Human takeover initiated during a proposed resolution
- Emergency event or preemption during a pending proposal
- Duplicate, out-of-order, or timestamp-skewed telemetry
- Dense regional traffic and degraded/unavailable upstream services

## Mandatory invariants

- Uncertain, degraded, or incomplete track data cannot be silently
  classified as conflict-free or safe.
- Every proposed resolution must pass independent deterministic constraint
  and safety validation before use.
- Mandatory horizontal and vertical separation requirements cannot be traded
  away for throughput or optimization gains.
- Conflict evaluation/resolution components cannot directly sign or dispatch
  flight commands.
- Active human takeover and emergency states must be rechecked prior to any
  execution step.
- All conflict inputs, outputs, resolutions, and policy decisions must be
  auditable with version and digest metadata.

## Model and detector limitations

- No trained conflict detection/resolution model weights or measured
  evaluation results are supplied in this repository specification.
- Probabilistic or learned conflict estimates are advisory unless
  independently validated and calibrated against defined safety rules.
- Simulated encounters and track noise models do not represent all physical
  navigation errors, sensor outages, or regulatory requirements.

## Proposed release gates

These are proposed pre-release gates, not observed results:

- Zero invalid resolution candidates accepted by the deterministic
  validator in the evaluation suite.
- Conflict recall, false-negative rate, and sample counts reported for every
  required scenario family.
- p99 runtime benchmarked against a stated maximum track count and load
  profile.
- Reproducible execution using stored seeds, dataset digests, and code
  revisions.
- Independent review of false negatives and failure cases before any
  rollout.

Simulation results are not proof of safe physical separation, collision
avoidance, or regulatory compliance.