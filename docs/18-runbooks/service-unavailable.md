
# Runbook: Service Unavailable

## Symptoms

- API requests fail or time out.
- Health checks report unavailable or unready.
- Error rates or dependency failures increase.
- A service is reachable but cannot complete its business operation.

## Triage

1. Confirm the affected service, region, cell, environment, and start time.
2. Check service dashboards, recent deployments, logs, traces, and dependency health.
3. Compare readiness, liveness, and business-operation health.
4. Determine whether the issue is isolated, regional, or shared across regions.
5. Check saturation, connection pools, queue depth, throttling, and credential errors.

## Containment

- Halt a suspected bad rollout using the approved release procedure.
- Reduce noncritical traffic or disable approved nonessential features.
- Apply bounded load shedding when dependencies are overloaded.
- Preserve safety-critical paths; do not redirect command traffic to an unvalidated service.
- Avoid restart loops that worsen database or Kafka overload.

## Recovery

1. Restore the failed dependency or roll back the verified faulty change.
2. Confirm the service uses compatible configuration and schema versions.
3. Validate readiness and a representative business transaction.
4. Confirm downstream queues are recovering.
5. Gradually restore traffic while watching errors and saturation.

## Escalate When

- Identity, authorization, or safety dependencies are unavailable.
- Mission ownership or command outcome is ambiguous.
- Multiple cells fail or data integrity is in question.
- The mitigation would change a safety-sensitive control path.

## Closure

Record the root cause or current hypothesis, affected operations, mitigation, recovery evidence, and follow-up actions.
