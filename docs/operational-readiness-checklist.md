
# Operational Readiness Checklist

## 1. Purpose

This checklist determines whether a service, workflow, or regional cell has the ownership, procedures, instrumentation, and recovery controls required for an operational handover.

It is intended for pre-release reviews and operational acceptance. A checked item must have supporting evidence.

## 2. Service ownership

- [ ] A named team or accountable role owns the service.
- [ ] Service purpose, boundaries, and dependencies are documented.
- [ ] An escalation path and support expectations are defined.
- [ ] API, event, configuration, and data ownership are documented.
- [ ] Known limitations and accepted risks are recorded.
- [ ] Operational contacts and handover procedures are available to authorized personnel.

## 3. Deployment and configuration

- [ ] Build and deployment procedures are reproducible.
- [ ] Environment-specific configuration is validated.
- [ ] Secrets are stored and injected through approved mechanisms.
- [ ] Deployment and rollback procedures have been tested.
- [ ] Database migrations have compatibility and rollback or forward-recovery plans.
- [ ] Resource requests, limits, and scaling behavior are defined.
- [ ] Dependency versions and container images are controlled.
- [ ] Configuration changes are auditable where required.

## 4. Health and observability

- [ ] Liveness and readiness checks have clear semantics.
- [ ] Critical business and operational metrics are emitted.
- [ ] Logs contain appropriate correlation identifiers and exclude secrets.
- [ ] Distributed traces cover important service boundaries where applicable.
- [ ] Dashboards expose service health, latency, error rates, saturation, and dependency health.
- [ ] Alerts have severity, owner, and response guidance.
- [ ] Alert thresholds have been evaluated against representative behavior.
- [ ] Telemetry retention and cardinality controls are configured.
- [ ] Observability failure does not silently compromise safety enforcement.

## 5. Reliability and dependency handling

- [ ] Remote calls have bounded timeouts.
- [ ] Retries are bounded and restricted to eligible operations.
- [ ] Idempotency is defined for retriable state-changing operations.
- [ ] Circuit breakers or equivalent isolation controls are used where justified.
- [ ] Queue lag, consumer failures, and overload are observable.
- [ ] Backpressure and load shedding are defined.
- [ ] Dependency failure behavior is documented.
- [ ] Restart and recovery behavior has been tested.
- [ ] Unknown external outcomes have explicit reconciliation procedures.

## 6. Data and recovery

- [ ] Authoritative data ownership is documented.
- [ ] Database migrations and integrity constraints are reviewed.
- [ ] Backup coverage and retention are defined.
- [ ] Restore procedures have been exercised.
- [ ] Recovery objectives are documented and supported by test evidence.
- [ ] Redis or other ephemeral state can be reconstructed or safely discarded.
- [ ] Event replay cannot repeat non-idempotent side effects.
- [ ] Data retention, archival, and deletion policies are documented.
- [ ] Regional data ownership and failover boundaries are explicit where applicable.

## 7. Security and audit

- [ ] Authentication and authorization tests pass.
- [ ] Least-privilege service and workload identities are configured.
- [ ] Network and tenant boundaries are documented and verified.
- [ ] Encryption and key-management responsibilities are defined.
- [ ] Secret rotation and credential revocation procedures are tested.
- [ ] Dependency and container vulnerability scanning is enabled.
- [ ] Security-sensitive operations produce audit records.
- [ ] Sensitive data is redacted from logs and traces.
- [ ] Incident response and vulnerability reporting procedures are available.

## 8. Safety-critical operational readiness

For any component that affects flight planning, operating modes, safety decisions, or commands:

- [ ] Safety responsibilities and authority boundaries are documented.
- [ ] Mandatory safety checks cannot be bypassed by AI-generated decisions.
- [ ] Authorization and command-integrity controls are enforced.
- [ ] Command expiry, sequence validation, and duplicate handling are tested.
- [ ] Human takeover and emergency preemption have been tested.
- [ ] Loss of required safety inputs produces the documented safe behavior.
- [ ] Stale route, airspace, and telemetry data are detected and handled.
- [ ] Failure and recovery scenarios are covered by simulation or appropriate integration tests.
- [ ] Safety-relevant events and decisions are auditable.
- [ ] Operators understand when the system must stop, degrade, or request intervention.

## 9. Operational procedures

- [ ] Runbooks exist for critical failure modes.
- [ ] Incident severity and escalation rules are documented.
- [ ] On-call personnel can access the required dashboards and procedures.
- [ ] Emergency communication paths have been exercised.
- [ ] Capacity and overload response procedures are documented.
- [ ] Maintenance and change procedures are defined.
- [ ] A tabletop or practical operational exercise has been completed where required.

## 10. Readiness decision

Record the following for every operational handover:

- Service, workflow, or cell:
- Version/release:
- Review owner:
- Review date:
- Scope assessed:
- Blocking findings:
- Accepted residual risks:
- Follow-up actions and owners:
- Decision: `Ready`, `Ready with Approved Actions`, or `Not Ready`.

## 11. Decision rules

`Ready` requires all mandatory controls to be evidenced. `Ready with Approved Actions` is permitted only where outstanding work is non-blocking and formally accepted by the appropriate owner. Safety, authorization, and other mandatory controls cannot be waived through an informal readiness decision.

A completed checklist is evidence of a review process, not a guarantee that incidents cannot occur.
