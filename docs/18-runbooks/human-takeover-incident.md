
# Runbook: Human Takeover Incident

## Purpose

Respond when a required human takeover is delayed, rejected, unavailable, or inconsistent with the reported mission state.

## Triage

1. Identify mission, drone, operating mode, takeover request, and current owner.
2. Confirm operator identity, authorization, availability, and applicable qualifications.
3. Inspect command sequence, acknowledgement, communications health, and mode-transition history.
4. Determine whether control is human, assisted, semi-autonomous, supervised, or fully autonomous.
5. Establish what is known and unknown about the physical state.

## Containment

- Prevent conflicting operators or autonomous controllers from issuing commands.
- Apply the approved mode-transition and emergency policies.
- Do not report takeover complete without required acknowledgement and state validation.
- If communications or state are uncertain, follow the approved emergency response procedure.

## Recovery

1. Restore the approved control and communications path.
2. Revalidate operator authorization and current mission ownership.
3. Reconcile pending commands before issuing new ones.
4. Execute the approved takeover protocol.
5. Verify the mode transition using trusted acknowledgements and telemetry.
6. Confirm that autonomous command issuance is constrained according to the new mode.
7. Record the operator, transition version, outcome, and unresolved issues.

## Escalation

Escalate immediately under the applicable safety procedure if a required takeover cannot be established or control authority is ambiguous.

## Closure

Confirm a single valid control authority, a verified mode state, reconciled command history, and documented incident evidence.
