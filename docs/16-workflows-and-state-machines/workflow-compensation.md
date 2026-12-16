# Workflow Compensation

## 1. Purpose

Workflow compensation defines how a multi-step process responds when a later step fails after earlier steps have committed.

Compensation is a domain action intended to restore an acceptable business condition. It is not a guarantee that all external effects can be undone.

## 2. Compensation contract

For every compensatable activity, define:

- Original activity and its durable outcome.
- Compensation action and owner.
- Preconditions and authorization.
- Idempotency key and duplicate behavior.
- Deadline and retry policy.
- Expected resulting state.
- Failure and escalation behavior.
- Evidence needed to verify completion.

## 3. Compensation states

A workflow may track:

- `COMPENSATION_PENDING`
- `COMPENSATING`
- `COMPENSATED`
- `COMPENSATION_FAILED`
- `RECONCILIATION_REQUIRED`
- `MANUAL_INTERVENTION_REQUIRED`

These are conceptual states. The actual state machine must avoid claiming successful compensation before verification.

## 4. Examples

| Original action | Possible compensation | Limitation |
|---|---|---|
| Temporary resource hold | Release hold | May already have expired or been consumed |
| Payment authorization | Void authorization | Provider outcome may be uncertain |
| Payment capture | Refund, if allowed | Not equivalent to erasing the original transaction |
| Reservation confirmation | Cancel reservation | May require customer communication or fees |
| Notification sent | Follow-up notification | Original message cannot be unsent |
| Mission assignment | Release or reassign resources | Must verify ownership and physical status first |

## 5. Execution order

Compensations commonly execute in reverse dependency order, but the correct sequence is domain-specific. A safety-critical action may require immediate operational handling before ordinary business compensation.

Each compensation is its own durable activity with retry, idempotency, and outcome recording.

## 6. Uncertain outcomes

If a forward action timed out, first determine whether it occurred. Do not compensate based solely on the absence of a response.

If compensation times out, persist an uncertain outcome and reconcile. Repeating the action is allowed only when its contract makes repetition safe.

## 7. Physical and safety-sensitive effects

No database compensation can reverse physical movement. If a command may have reached a drone, inspect trusted receipts and telemetry and use the approved mission-recovery or emergency workflow.

Do not issue a second command merely to “undo” an unknown first command.

## 8. Completion criteria

A saga is fully compensated only when every required compensating action has a verified acceptable outcome. If some actions are irreversible or unresolved, the workflow must record the residual condition and escalate rather than reporting a clean rollback.