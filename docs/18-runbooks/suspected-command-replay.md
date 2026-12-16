
# Runbook: Suspected Command Replay

## Objective

Contain suspected duplicate, stale, unauthorized, or replayed physical commands.

## Indicators

- Repeated command IDs or sequence numbers
- Expired command envelopes presented for execution
- Unexpected signing-key or identity use
- Device acknowledgements inconsistent with the mission log
- Command delivery from a stale region or former owner
- Duplicate transport attempts with unclear execution outcome

## Immediate Response

1. Declare and escalate according to the safety/security incident policy.
2. Identify affected drones, missions, command IDs, gateways, regions, and time window.
3. Preserve gateway logs, signatures, receipts, sequence data, and audit records.
4. Restrict suspicious command sources and prevent stale owners from issuing further commands.
5. Do not blindly resend commands or delete duplicate records to make state appear consistent.

## Investigation

- Validate signatures and key status.
- Compare command identity, sequence, expiry, authorization, and ownership epoch.
- Determine whether the command reached the device.
- Correlate trusted receipts and telemetry with mission state.
- Identify whether the problem is transport duplication, application replay, compromised credentials, or data corruption.

## Recovery

1. Revoke or rotate compromised credentials where justified.
2. Correct the replay-prevention or sequencing defect.
3. Reconcile each potentially affected command.
4. Keep uncertain physical outcomes explicitly indeterminate.
5. Restore command issuance only after security and safety owners approve.

## Closure

Record evidence, confirmed impact, affected identities, command outcomes, containment actions, and prevention work.
