# Command Safety

## 1. Purpose

Command Safety prevents unauthorized, stale, duplicated, incorrectly sequenced, or unsafe commands from reaching a drone or fleet-control endpoint.

A command represents a proposed physical or operational effect. An API response or transport acknowledgment does not, by itself, prove that the drone executed the command.

## 2. Command Envelope

A command envelope should include:

- Unique command ID and idempotency key.
- Mission and route IDs with versions.
- Drone or target identity.
- Command type and validated parameters.
- Issuer identity and authorization context.
- Monotonic sequence or equivalent ordering metadata.
- Creation time and expiry.
- Ownership epoch or fencing token where applicable.
- Safety decision reference.
- Integrity protection or digital signature.
- Correlation and audit identifiers.

The exact fields depend on the transport and device protocol, but the security and ordering semantics must be preserved end to end.

## 3. Validation Pipeline

1. Authenticate the issuer.
2. Validate command schema and target identity.
3. Check authorization and operating mode.
4. Verify mission, route, and ownership versions.
5. Validate idempotency and sequence.
6. Reject expired or superseded commands.
7. Evaluate command-specific safety preconditions.
8. Verify integrity protection and signing requirements.
9. Enforce emergency preemption rules.
10. Dispatch through the trusted gateway.
11. Track acknowledgment, telemetry, and outcome.
12. Reconcile uncertain execution.

## 4. Ordering and Idempotency

Commands use explicit ordering semantics. Duplicate delivery must not create duplicate physical effects where the device or protocol supports deduplication.

If the command outcome is unknown, do not assume that the command was never executed. Query receipts or telemetry, reconcile the device state, and determine a safe next action.

## 5. Expiry and Supersession

Commands have a bounded validity period. The gateway rejects commands that have expired or refer to superseded state, except where a narrowly defined emergency policy explicitly permits processing.

Expiry checks must use trustworthy time semantics and account for known clock uncertainty.

## 6. Emergency Commands

Emergency behavior is governed by a dedicated policy. Emergency commands may preempt ordinary queued work only through an authenticated, explicitly authorized mechanism. They must not bypass integrity checks or applicable onboard protections.

## 7. Failure Handling

If dispatch fails before acceptance, the command may be retried under its idempotency contract. If acceptance or execution is uncertain, transition to reconciliation instead of blindly issuing a replacement command.

## 8. Audit

Record issuer, target, command identity, versions, validation outcomes, signature verification, dispatch attempts, receipts, and final observed outcome.

## 9. Acceptance Criteria

No command reaches the trusted dispatch boundary without required authorization, safety checks, sequencing, expiry validation, and integrity verification. Unknown outcomes remain explicitly unknown until reconciled.