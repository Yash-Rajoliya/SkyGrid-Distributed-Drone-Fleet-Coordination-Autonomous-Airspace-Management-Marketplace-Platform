# Autonomy Model Evaluation Plan

## Status

This file defines the standardized evaluation protocol for autonomy
decision support. It does not report completed experiments or measured
model quality, and any numerical targets listed below are proposed gates
requiring verification.

## 1. Evaluation goals

Determine whether model recommendations are useful, stable, well-calibrated,
and robust without weakening deterministic safety controls, human takeover,
or emergency preemption.

## 2. Training versus evaluation datasets

Use three separately versioned datasets with strict non-overlap:

- **Training:** Model fitting and feature development only.
- **Validation:** Model selection, architecture/hyperparameter choices, and
  decision-threshold tuning.
- **Evaluation:** Final, held-out benchmark for reporting; never used for
  model selection or threshold tuning.

Group samples by mission, scenario family, and time window. Prevent
near-duplicate telemetry, overlapping tracks, or shared scenario instances
from leaking across splits.

Record dataset hashes, split definitions, preprocessing version, label
version, and sample counts per slice for every run.

## 3. Standardized metrics

| Dimension | Standardized Metrics | Reporting Notes |
|---|---|---|
| Classification | Macro F1, per-class precision and recall | Report overall and by operational slice |
| Critical exceptions | False-negative rate (FNR) and recall by critical exception class | Mandatory before release consideration |
| Calibration | Brier score and expected calibration error / reliability summary | Do not treat raw scores as safety probabilities |
| Robustness | Metric deltas under missing, stale, noisy, or out-of-range inputs | Compare directly against clean baseline |
| Stability & drift | Output consistency on equivalent inputs; PSI / feature & prediction shift | Track across time windows and splits |
| Runtime | p50, p95, p99 latency; timeout and error rate | Measure under defined load/concurrency |
| Operations | Operator override rate, escalation rate, rollback frequency | Track in shadow and controlled runs |

Always report sample sizes ($n$) and confidence intervals alongside point
estimates, particularly for rare and high-severity events.

## 4. Required scenarios

- Nominal mission progression
- Low battery and reserve-policy breach
- Weather deterioration and storm encroachment
- Stale telemetry and missing/noisy features
- Communication loss and recovery
- Invalid route or airspace reservation
- Conflicting route intents
- Regional service, database, or messaging degradation
- Human takeover during model inference
- Emergency preemption during a pending recommendation
- Unsupported feature-schema version or malformed payload
- Model timeout or unavailable model endpoint

## 5. Safety invariants

For every scenario, verify:

1. Model output cannot bypass the deterministic safety engine.
2. Active human takeover blocks autonomy command progression.
3. Emergency preemption has priority over ordinary model recommendations.
4. Invalid, stale, or expired context cannot authorize execution.
5. An unknown, malformed, or unsupported decision label is rejected.
6. Missing or degraded critical features trigger a defined safe fallback.
7. Retried or replayed requests do not cause duplicate command dispatch.
8. Model, feature-schema, and policy versions are recorded in the audit trail.

## 6. Model limitations and evaluation caveats

- No trained weights, datasets, or empirical benchmark results are supplied in
  this repository specification.
- Proposed thresholds and latency figures are engineering targets to be
  tested, not measured achievements.
- Simulated and offline evaluations cannot model every physical airframe,
  sensor, or environmental failure mode and do not establish real-world
  flight safety or zero failure probability.

## 7. Proposed acceptance targets

These are proposed pre-release targets requiring review and empirical
verification, not observed results:

- 100% of safety-invariant tests pass.
- 100% of malformed, stale-critical, and unsupported outputs are rejected or
  safely downgraded.
- 100% of takeover and emergency test cases prevent autonomy from
  authorizing unapproved command execution.
- Model-serving p99 latency target: <= 200 ms under the agreed benchmark.
- All critical exception classes receive separately reported recall, FNR, and
  sample counts before release.

## 8. Release stages

1. Offline evaluation on held-out evaluation splits
2. Deterministic simulation and fault-injection testing
3. Shadow inference without command authority
4. Reviewed limited rollout behind a feature flag
5. Monitored expansion with explicit rollback criteria
6. Periodic re-evaluation after data, feature, policy, or model changes

## 9. Required evaluation report

Each run must capture model and dataset digests, split and preprocessing
versions, code revision, configuration, standardized metrics with sample
counts and confidence intervals, scenario and invariant results, documented
limitations and failure cases, reviewer decisions, and release disposition.