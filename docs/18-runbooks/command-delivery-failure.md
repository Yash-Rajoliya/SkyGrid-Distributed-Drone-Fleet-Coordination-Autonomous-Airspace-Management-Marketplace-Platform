
# Runbook: Command Delivery Failure

## Safety Priority

A command-delivery timeout means the outcome is unknown unless trusted evidence proves otherwise. The command may have reached the device even when the platform did not receive an acknowledgement.

## Triage

1. Capture mission ID, command ID, command sequence, expiry, authorization decision, and signing-key version.
2. Inspect gateway health, connectivity, queue state, transport acknowledgements, and device receipts.
3. Determine whether the command was rejected, never sent, accepted, or has an unknown outcome.
4. Check for duplicate attempts and conflicting commands.
5. Verify mission ownership and current safety-policy versions.

## Containment

- Block stale or expired commands.
- Stop automatic retries if execution may already have occurred.
- Prevent later commands from violating required ordering.
- Restrict the mission if current physical state cannot be established.
- Preserve command audit records and gateway evidence.

## Recovery

1. Restore the delivery path.
2. Query available trusted device receipts and telemetry.
3. Reconcile the command's physical outcome.
4. If confirmed not executed, issue a new command only through the normal authorization and safety pipeline.
5. If executed, update mission state without resending.
6. If unresolved, retain an indeterminate state and escalate.

## Required Command Controls

Command identity, idempotency key, sequence, expiry, authorization, safety validation, signing, and audit evidence must remain intact. A retry must not silently renew an expired command's authority.

## Closure

Verify command outcome, sequence consistency, mission state, and documented disposition of every uncertain attempt.
