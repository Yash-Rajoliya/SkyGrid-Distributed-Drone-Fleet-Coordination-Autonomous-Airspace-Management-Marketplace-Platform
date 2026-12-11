# Idempotency

## 1. Purpose

Idempotency allows a retried operation to produce the same logical result without duplicating its business effect.

## 2. Required Scope

Apply idempotency to operations such as mission creation, reservation confirmation, command submission, event consumption, archive jobs, and externally visible workflow steps.

## 3. Request Idempotency

A request key must have a defined scope, such as tenant, operation type, and client identity. Store the key alongside a request fingerprint and result reference. Reuse of the same key with a materially different request must be rejected.

A repeated request with the same key returns the previously recorded logical result, subject to authorization and data-access rules.

## 4. Consumer Idempotency

Consumers should use stable event IDs and durable processing records or naturally idempotent upserts. Where a consumer updates domain state, commit the effect and processed-event marker atomically when possible.

## 5. Physical Commands

A command needs a stable command ID, sequence, target, mission or control scope, expiry, and authorization reference. Retransmission must retain the same command identity. The drone or gateway should reject duplicate or stale commands according to the supported protocol.

A timeout does not prove the command was not executed. Query or reconcile the outcome before creating a new physical action.

## 6. Retention

Idempotency records must survive the maximum supported retry and replay window. Expiring them earlier can make a delayed duplicate appear new. Safety-critical command deduplication may require longer retention or durable sequence state.

## 7. Testing

Test simultaneous duplicate requests, retries after lost responses, consumer crashes after side effects, and duplicate commands after reconnection.

## 8. Related Documents

- `duplicate-command-prevention.md`
- `command-sequencing.md`
- `exactly-once-vs-at-least-once.md`