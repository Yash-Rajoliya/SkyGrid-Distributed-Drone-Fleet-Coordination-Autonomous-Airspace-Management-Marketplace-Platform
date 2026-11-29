# Autonomy Model Evaluation Plan

## Status

This file defines the evaluation protocol. It does not report completed
experiments or measured model quality.

## 1. Evaluation goals

Determine whether model recommendations are useful, stable, well-calibrated,
and robust without weakening deterministic safety controls.

## 2. Dataset separation

Use three separately versioned datasets:

- Training: model fitting and feature development
- Validation: model selection and threshold tuning
- Evaluation: final, held-out reporting

Group samples by mission and time window. Prevent near-duplicate telemetry
from appearing across different splits.

Record dataset hashes, preprocessing version, label version, and split
methodology for every run.

## 3. Metrics

| Dimension | Metrics |
|---|---|
| Classification | Macro F1, per-class precision and recall |
| Critical exceptions | False-negative rate by exception class |
| Calibration | Brier score or an appropriate calibration metric |
| Robustness | Results under missing, stale, and noisy features |
| Drift | Feature and prediction distribution changes |
| Runtime | p50, p95, p99 latency; error rate |
| Operations | Operator overrides, escalation rate, rollback frequency |

Report confidence intervals and sample sizes, particularly for rare events.

## 4. Required scenarios

- Nominal mission progression
- Low battery and reserve-policy breach
- Weather deterioration
- Stale telemetry
- Communication loss and recovery
- Invalid route or airspace reservation
- Conflicting route intents
- Regional service degradation
- Human takeover during model inference
- Emergency preemption during a pending recommendation
- Unsupported feature-schema version
- Model timeout or unavailable model endpoint

## 5. Safety invariants

For every scenario, verify:

1. Model output cannot bypass the safety engine.
2. Active human takeover blocks autonomy command progression.
3. Emergency preemption has priority over ordinary model recommendations.
4. Invalid or expired context cannot authorize execution.
5. An unknown decision label is rejected.
6. Missing critical features trigger a defined safe fallback.
7. Replayed requests do not cause duplicate command dispatch.
8. Model and policy versions are recorded in the audit trail.

## 6. Proposed acceptance targets

These are initial engineering targets requiring review, not observed results.

- 100% of safety-invariant tests pass.
- 100% of malformed and unsupported outputs are rejected.
- 100% of takeover/emergency test cases prevent autonomy from authorizing
  command execution.
- Model-serving p99 latency target: <= 200 ms under the agreed benchmark.
- All critical exception classes receive separately reported recall and
  false-negative analysis before release.

Do not claim a zero real-world failure probability based on finite tests.

## 7. Release stages

1. Offline evaluation
2. Deterministic simulation and fault-injection testing
3. Shadow inference without command authority
4. Reviewed limited rollout behind a feature flag
5. Monitored expansion with rollback criteria
6. Periodic re-evaluation after data, feature, policy, or model changes

## 8. Required evaluation report

Each run must capture model and dataset digests, code revision, configuration,
metrics, scenario results, known limitations, reviewer decisions, and
release disposition.