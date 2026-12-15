# Canary Deployment

## 1. Purpose

Reduce release risk by exposing a new version to a limited, controlled cohort before broader rollout.

## 2. Canary Scope

A cohort may be a small traffic percentage, a selected noncritical tenant, a dedicated test cell or a bounded service instance group. For mission-sensitive services, cell- or workload-based isolation may be safer than arbitrary request sampling.

## 3. Preconditions

- Compatible API and event contracts.
- Safe database schema state.
- Known artifact and configuration versions.
- Defined baseline and canary metrics.
- Automated or operator-controlled abort conditions.
- Verified command and safety isolation for test traffic.
- Clear release owner and rollback procedure.

## 4. Evaluation

Compare canary and baseline using request success, latency distributions, saturation, consumer lag, error classes, business outcomes and safety-related indicators.

Avoid making a decision from aggregate metrics that hide a regional or tenant-specific failure.

## 5. Promotion

Promote only when the observation window, sample size and required gates are satisfied. The window must be appropriate to the traffic volume and the failure mode under evaluation.

## 6. Abort

Stop promotion when a required threshold is breached, safety invariants fail, telemetry is insufficient, or the cohort behaves unexpectedly. The release controller must not auto-promote merely because no alert fired.

## 7. Rollback and Reconciliation

Route new work away from the canary or restore the prior compatible version. Preserve durable records and reconcile in-flight operations. Do not blindly retry commands that may already have reached a drone.

## 8. Limitations

Canary success reduces risk but does not guarantee safety in every region, workload or environmental condition. Use representative cohorts and staged expansion.