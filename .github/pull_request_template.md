## Summary

<!-- Describe the change and the problem it solves. -->

## Change type

- [ ] Feature
- [ ] Bug fix
- [ ] Refactor
- [ ] Performance
- [ ] Security
- [ ] Infrastructure / CI
- [ ] Documentation
- [ ] Safety-critical behavior

## Architecture impact

- Services, APIs, events, schemas, or infrastructure affected:
- Backward-compatibility impact:
- ADR or design document updated, if applicable:

## Validation

- [ ] Unit tests added or updated
- [ ] Integration / contract tests added or updated, where applicable
- [ ] Linting and static analysis run
- [ ] Relevant simulation or regression tests run
- [ ] Database migration reviewed, if applicable
- [ ] Monitoring, logs, alerts, and dashboards considered

**Commands executed and actual results:**

<!-- Paste commands and results. Do not claim checks passed unless they were run. -->

## Safety review

- [ ] No change to command authorization or deterministic safety enforcement
- [ ] AI/autonomy outputs remain advisory and cannot bypass safety validation
- [ ] Emergency preemption and human takeover behavior preserved
- [ ] Stale commands, duplicate events, and fencing-token behavior considered
- [ ] Failure behavior is conservative and documented

If any item is not applicable, explain why. If safety-critical behavior changes, identify the designated safety reviewer.

## Security and privacy

- [ ] No secrets or credentials committed
- [ ] Authentication and authorization reviewed
- [ ] PII and sensitive telemetry handling reviewed
- [ ] Dependencies and container changes reviewed
- [ ] Least-privilege access preserved

## Deployment and recovery

- [ ] Feature flags or staged rollout considered
- [ ] Database and event-schema compatibility checked
- [ ] Rollback or forward-recovery plan documented
- [ ] Operational alerts and runbooks updated where needed

## Evidence

<!-- Add relevant screenshots, logs, benchmark results, or simulation reports. -->
