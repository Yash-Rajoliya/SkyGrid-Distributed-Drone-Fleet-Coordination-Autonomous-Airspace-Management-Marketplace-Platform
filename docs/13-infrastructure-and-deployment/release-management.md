# Release Management

## 1. Purpose

Control the promotion of code, configuration, infrastructure and schema changes into production.

## 2. Release Unit

A release record should identify service and artifact versions, source revisions, configuration changes, schema changes, affected cells, dependencies, owners and validation evidence.

## 3. Readiness Review

Review functional correctness, security, safety regression, performance, observability, operational readiness, compatibility, migration impact and rollback or recovery procedures.

## 4. Release Types

- Routine backward-compatible service release.
- Infrastructure or platform upgrade.
- Database schema migration.
- Safety-policy or configuration change.
- Model or prompt update.
- Emergency fix.

Each type may require different approval and validation.

## 5. Progressive Promotion

Promote from a test environment to a limited deployment cohort and then to broader regions or cells. Define gates and stop conditions before rollout begins.

## 6. Compatibility

During mixed-version operation, old and new instances must interoperate through supported API, event and database contracts. Do not assume simultaneous deployment across all regions.

## 7. Release Freeze and Emergency Change

Release freezes and emergency exceptions should be defined by operational policy. Emergency changes still require traceability, risk assessment, verification and retrospective review.

## 8. Rollback Decision

Rollback is appropriate only when it restores a safe state and remains compatible with durable data and in-flight work. For irreversible side effects, use forward recovery or reconciliation rather than pretending the operation can be undone.

## 9. Release Evidence

Record start and end times, cohorts, health metrics, failed gates, approvals, rollback decisions and final state.

## 10. Ownership

Each release has a release owner and a service owner. Regional operators must know which release is active in each cell and how to stop further promotion.