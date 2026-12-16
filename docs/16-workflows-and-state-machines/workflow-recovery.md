# Workflow Recovery

## 1. Purpose

Workflow recovery restores progress after interruption while preserving business invariants, ownership, and a correct understanding of external effects.

Recovery is not simply restarting a worker at the last in-memory instruction. It reconstructs execution from durable records and reconciles uncertain outcomes.

## 2. Recovery triggers

- Worker or scheduler crash.
- Workflow store outage or restoration.
- Broker outage or consumer lag.
- Regional cell disruption.
- Lease expiry or ownership transfer.
- Activity timeout with uncertain outcome.
- Incompatible workflow deployment.
- Corrupt or incomplete history.
- External provider inconsistency.
- Mission state divergence from telemetry or command receipts.

## 3. Recovery procedure

1. **Identify:** Locate the workflow, owner, definition version, and business aggregate.
2. **Freeze unsafe progression:** Prevent new non-idempotent effects while outcome or ownership is uncertain.
3. **Load durable history:** Restore state, completed activities, timers, signals, and effect intents.
4. **Validate ownership:** Check current regional and mission ownership, lease, and fencing epoch.
5. **Reconcile effects:** Inspect provider records, command receipts, telemetry, and authoritative domain state.
6. **Revalidate invariants:** Re-check resource versions, deadlines, authorization, and safety policy.
7. **Choose recovery path:** Resume, retry a proven-safe activity, compensate, replan, cancel, or escalate.
8. **Record the decision:** Persist recovery reason, evidence, actor, and selected path.
9. **Resume under guard:** Continue only when all required preconditions are satisfied.
10. **Verify completion:** Confirm the expected state and close the recovery record.

## 4. Regional failover

Regional failover must not assume that network unreachability means the previous owner has stopped. Ownership transfer requires the defined lease and fencing protocol.

The new owner must restore durable state, establish authority, reconcile in-flight commands, and revalidate mission and safety inputs before resuming.

## 5. Physical command recovery

Never blindly replay physical commands from workflow history. A historical command intent may already have reached the drone even when the workflow did not record an acknowledgement.

Use trusted receipts and telemetry to determine the outcome. If evidence is insufficient or contradictory, retain `RECONCILIATION_REQUIRED` or another explicit indeterminate state and escalate through the approved operational process.

## 6. Recovery outcomes

Possible outcomes include:

- Resume from a verified checkpoint.
- Retry an idempotent activity.
- Apply a verified compensation.
- Rebuild a projection.
- Replan using current inputs.
- Cancel through the domain's approved procedure.
- Require operator intervention.
- Remain paused pending evidence.

## 7. Recovery controls

Recovery tooling must be authorized, audited, rate-limited, and observable. Bulk recovery requires bounded concurrency and safeguards against overwhelming dependencies.

## 8. Testing

Test recovery from crashes at every activity boundary, lease transfer, missing events, duplicate signals, stale timers, schema changes, provider uncertainty, and regional failure.

## 9. Completion criteria

Recovery is complete only when the workflow's persisted state matches verified domain outcomes, ownership is valid, unresolved side effects are addressed or explicitly escalated, and the recovery evidence is recorded.