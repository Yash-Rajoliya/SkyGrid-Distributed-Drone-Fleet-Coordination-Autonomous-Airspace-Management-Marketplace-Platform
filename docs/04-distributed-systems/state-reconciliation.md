# State Reconciliation

## 1. Purpose

State reconciliation resolves uncertainty between platform records, command transport evidence, drone-reported state, and observed operational outcomes.

## 2. Reconciliation Inputs

- Authoritative mission record and version.
- Mission transition history.
- Current owner epoch and lease status.
- Command IDs, sequence numbers, signatures' metadata, and dispatch attempts.
- Gateway and drone acknowledgements.
- Telemetry sequences and timestamps.
- Route-plan and safety-decision versions.
- External observations where available.

## 3. Reconciliation States

A workflow may classify an operation as `CONFIRMED_NOT_SENT`, `SENT_OUTCOME_UNKNOWN`, `ACKNOWLEDGED`, `REPORTED_EXECUTED`, `RECONCILED_SUCCESS`, `RECONCILED_FAILURE`, or `MANUAL_REVIEW_REQUIRED`. Exact states must be aligned with the implementation contract.

## 4. Procedure

1. Freeze conflicting new actions if uncertainty could create risk.
2. Retrieve authoritative records and durable event evidence.
3. Verify ownership and command sequence.
4. Request fresh status or telemetry through supported interfaces.
5. Compare expected and observed outcomes.
6. Apply deterministic policy to determine whether continuation is safe.
7. Record evidence, discrepancy, decision, and operator involvement.
8. Resume, compensate, abort, or escalate as appropriate.

## 5. Never Infer from a Timeout

A timeout means the response was not observed within a deadline. It does not prove that the operation failed. This is especially important when the remote side may have physically executed a command.

## 6. Replay

Replaying historical events for state reconstruction must be isolated from live command dispatch. Any newly issued command requires fresh authorization, safety validation, current ownership, and a new command identity.

## 7. Observability

Track unknown-outcome count, reconciliation age, manual-review backlog, conflicting telemetry, and time from uncertainty detection to resolution.

## 8. Related Documents

- `consistency-model.md`
- `duplicate-command-prevention.md`
- `regional-failover.md`
- `../03-data/historical-flight-data.md`