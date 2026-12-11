
# Production Readiness Checklist

## 1. Purpose

This checklist governs release approval for production deployment. It is stricter than an operational handover checklist because it requires evidence that the deployed release satisfies its acceptance criteria under representative conditions.

Do not approve production readiness solely because a service starts successfully or its unit tests pass.

## 2. Release identity and scope

- [ ] Release version, commit, build artifact, and deployment configuration are identifiable.
- [ ] The release scope and affected services are documented.
- [ ] All required code reviews and CI checks have passed.
- [ ] Required API and event contract compatibility checks have passed.
- [ ] Database migration compatibility has been assessed.
- [ ] Dependencies and container images have been scanned and approved.
- [ ] Known defects and limitations are documented.
- [ ] Rollback or forward-recovery procedures are defined.

## 3. Functional correctness

- [ ] Acceptance tests cover the required behavior.
- [ ] Invalid inputs and unauthorized operations are rejected.
- [ ] State transitions enforce their documented guards.
- [ ] Cross-service workflows recover from partial failure.
- [ ] Duplicate requests and duplicate event delivery are handled safely.
- [ ] Timeout and unknown-outcome behavior is tested.
- [ ] Integration and end-to-end tests pass in a representative environment.

## 4. Safety and command integrity

Required for releases that can affect mission execution, autonomous behavior, or physical commands:

- [ ] Applicable safety requirements are traceable to implementation and tests.
- [ ] Mandatory safety checks execute before command authorization.
- [ ] AI proposals cannot bypass deterministic safety and authorization controls.
- [ ] Commands have the required expiry, sequence, authorization, and integrity protection.
- [ ] Stale-owner and replay scenarios are tested.
- [ ] Human takeover and emergency preemption are tested under race and failure conditions.
- [ ] Loss of required safety inputs follows the approved safe behavior.
- [ ] Mission recovery does not blindly repeat potentially executed physical actions.
- [ ] Safety regression tests pass against the release candidate.
- [ ] Safety review findings are resolved or formally dispositioned by authorized reviewers.

## 5. Security and privacy

- [ ] Authentication, authorization, and tenant-isolation tests pass.
- [ ] Service identities have least-privilege permissions.
- [ ] Secrets and signing keys are managed through approved systems.
- [ ] Key rotation and credential revocation have defined procedures.
- [ ] Sensitive data is protected in transit and at rest as required.
- [ ] Audit logging covers critical security and domain actions.
- [ ] Security scanning findings meet release policy.
- [ ] Threat-model changes and security review findings are addressed.
- [ ] Data retention and deletion behavior is consistent with applicable requirements.
- [ ] External integrations are configured with appropriate scopes and limits.

## 6. Performance and capacity

- [ ] Workload profile and performance acceptance criteria are documented.
- [ ] Load tests cover expected steady-state and peak conditions.
- [ ] Stress tests identify behavior beyond the intended operating envelope.
- [ ] Soak tests evaluate sustained operation where relevant.
- [ ] API latency, error rate, and resource saturation are measured.
- [ ] Database and spatial-query performance are evaluated.
- [ ] Telemetry and event-processing throughput are measured.
- [ ] Backpressure and load shedding are validated.
- [ ] Autoscaling behavior and scaling limits are tested.
- [ ] Results identify test environment, data volume, concurrency, and software version.
- [ ] Cost implications are reviewed for the intended operating envelope.

Do not claim that the platform meets a scale target unless the corresponding reproducible benchmark evidence exists.

## 7. Reliability and recovery

- [ ] Dependency outages have been tested.
- [ ] Retry storms and queue overload are addressed.
- [ ] Restart and process termination behavior is tested.
- [ ] Consumer lag and failed-message recovery are observable.
- [ ] Backup and restore procedures have been exercised.
- [ ] Recovery objectives are documented and supported by results.
- [ ] Regional failover is tested if the release depends on it.
- [ ] Ownership transfer and split-brain prevention are validated where applicable.
- [ ] Data reconciliation after recovery is defined and tested.
- [ ] Rollback does not create incompatible schemas, duplicate actions, or unsafe command states.

## 8. Observability and operations

- [ ] Required metrics, logs, and traces are available.
- [ ] Dashboards show the service's key health and business indicators.
- [ ] Alerts route to an accountable owner.
- [ ] SLI and SLO definitions are approved where applicable.
- [ ] Runbooks cover expected critical incidents.
- [ ] On-call and escalation arrangements are confirmed.
- [ ] Operational readiness review has been completed.
- [ ] Release health can be evaluated during and after deployment.
- [ ] There is a defined procedure for stopping or rolling back rollout.

## 9. Deployment and change management

- [ ] Environment configuration is reviewed.
- [ ] Infrastructure changes are version-controlled.
- [ ] Deployment health checks and rollout gates are configured.
- [ ] Canary or staged rollout is used where appropriate.
- [ ] Database changes support the rollout and rollback strategy.
- [ ] Feature flags have owners and review/expiry rules.
- [ ] Post-deployment verification is documented.
- [ ] Release communication and change records are complete.

## 10. Production approval record

- Release identifier:
- Deployment environment and region/cell:
- Services affected:
- Test and benchmark evidence:
- Security review:
- Safety review, if applicable:
- Operational review:
- Known limitations:
- Accepted residual risks:
- Rollback owner and trigger conditions:
- Approving roles:
- Decision: `Approved`, `Approved with Conditions`, or `Rejected`.

## 11. Approval policy

Any unresolved issue that can compromise mandatory safety, authorization, command integrity, data integrity, or recovery correctness blocks approval unless an explicitly authorized and valid governance process defines an allowable disposition. Schedule pressure is not a justification for bypassing mandatory controls.

Approval applies to the specific release and deployment scope assessed. Material changes to code, configuration, infrastructure, model versions, or operating policy may require reassessment.
