# Workflow Timeouts

## 1. Purpose

Workflow timeouts bound how long the system waits for an activity, dependency, signal, or business decision before taking a defined next step.

A timeout is a control signal, not proof that the timed-out operation did not occur.

## 2. Timeout categories

- **Activity timeout:** Bounds one activity attempt.
- **Schedule-to-start timeout:** Bounds waiting for a worker to begin an activity.
- **Workflow deadline:** Bounds the overall business process.
- **Signal deadline:** Bounds waiting for an expected event or human response.
- **Resource lease expiry:** Ends ownership under the lease contract.
- **Business expiry:** Makes a request, reservation, plan, or command no longer valid.

These timers have different semantics and must not be substituted for one another.

## 3. Timeout design

Each timeout policy should define:

- What clock and timestamp source it uses.
- Whether the timeout is a hard deadline or a warning threshold.
- Whether the activity can be retried.
- Whether the external outcome may be uncertain.
- Whether compensation is permitted.
- The resulting state and escalation path.
- Whether a late response may still be accepted.
- How the timeout is cancelled or superseded.

## 4. Durable timers

Timers must survive worker restarts. Timer records should include a generation or workflow version so a stale timeout cannot override a newer successful transition.

Timer delivery may be duplicated or delayed; validate current state and deadline before applying the timeout transition.

## 5. Timeout versus expiry

A workflow activity timing out does not necessarily mean the business request has expired. Conversely, a command can expire even when its workflow is still running.

Command expiry is enforced at the command boundary, independently of the workflow timer.

## 6. External side effects

If a request times out after being sent to an external provider, the result may be unknown. Query provider status, inspect durable receipts, or use the domain's reconciliation process before retrying or compensating.

For physical commands, do not blindly resend after a timeout. Reconcile the command's status with trusted receipts and telemetry, then evaluate current authorization and safety.

## 7. Timeout response

Possible responses include retrying a safe idempotent activity, requesting operator input, marking a dependency unavailable, expiring a reservation, entering reconciliation, or escalating an incident. The chosen action must be explicit for each workflow.

## 8. Monitoring

Track timeout count, deadline misses, late signals, stale timer rejection, uncertain external outcomes, and workflows stuck in wait states.

## 9. Testing

Test timeout races, delayed timers, duplicate timer delivery, activity completion concurrent with timeout, worker restart, external response after timeout, and command expiry independent of workflow expiry.