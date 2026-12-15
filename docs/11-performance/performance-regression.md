# Performance Regression

## 1. Purpose

Detect and manage changes that materially worsen latency, throughput, resource consumption or operational stability.

## 2. Regression Sources

Potential sources include algorithm changes, schema migrations, dependency upgrades, query-plan shifts, larger payloads, logging overhead, serialization changes, partition skew and increased concurrency.

## 3. Baselines

Maintain baselines for representative workloads and environments. Baselines should include successful throughput, latency distributions, error rate, CPU, memory, database cost, queue lag and result quality where applicable.

Update baselines only through reviewed changes, not automatically after every regression.

## 4. CI Checks

Run fast microbenchmarks or focused performance tests in CI where results are sufficiently stable. Run larger load and soak tests in controlled environments. Compare like-for-like workloads and record variance.

## 5. Regression Policy

Define materiality thresholds per component and metric. Account for measurement noise, environment drift and functional changes. A threshold crossing should trigger investigation; it is not by itself proof of a code defect.

## 6. Safety-Related Regressions

Treat missed safety-evaluation deadlines, increased stale-input use, increased indeterminate outcomes, incorrect command ordering and loss of auditability as correctness or safety regressions, not merely performance issues.

## 7. Response

1. Confirm the result is reproducible.
2. Identify the changed component or dependency.
3. Compare profiles, traces, query plans and resource measurements.
4. Assess functional and safety impact.
5. Revert, optimize or adjust the approved capacity plan.
6. Add a regression test when practical.
7. Document the outcome and update the baseline through review.

## 8. Release Gates

Performance-sensitive releases should meet approved budgets or have an explicit, time-bounded exception with owner, risk assessment and mitigation. No exception may waive mandatory safety and authorization controls.