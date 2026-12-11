# Command Sequencing

## 1. Purpose

Command sequencing establishes an enforceable progression of commands within a declared mission or control scope.

## 2. Command Envelope

A command should carry:
- `command_id`
- `drone_id` or target scope
- `mission_id` where applicable
- `sequence_number`
- `ownership_epoch`
- `issued_at` and `expires_at`
- `authorization_reference`
- `safety_decision_reference`
- `policy_version`
- `payload_schema_version`
- `correlation_id`

Cryptographic signing details and key material are handled by the command-signing subsystem and are never exposed in ordinary logs.

## 3. Acceptance Rules

The receiving boundary validates identity, signature, authorization, expiry, target, sequence, ownership epoch, and current safety constraints. Unsupported schemas and stale epochs are rejected.

## 4. Acknowledgement Semantics

Track separately:
- Accepted by platform.
- Authorized and signed.
- Dispatched to transport.
- Acknowledged by gateway or drone.
- Reported executed.
- Reconciled outcome.

These states are not interchangeable.

## 5. Sequence Recovery

After reconnect or failover, obtain the latest accepted sequence and current ownership epoch from trusted records and supported drone/gateway evidence. If the sequence is uncertain, block conflicting commands and enter the defined reconciliation procedure.

## 6. Related Documents

- `command-ordering.md`
- `mission-ownership.md`
- `state-reconciliation.md`