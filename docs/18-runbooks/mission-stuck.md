
# Runbook: Mission Stuck

## Symptoms

- A mission remains in one state beyond its expected operational window.
- State transitions repeatedly fail.
- Mission progress disagrees with telemetry or command receipts.
- A mission lease or workflow task appears stalled.

## Triage

1. Capture the mission ID, region, owner, state, version, lease epoch, and last transition.
2. Inspect workflow history, transition errors, outbox events, consumer lag, and dependency health.
3. Review the last issued command and its acknowledgement status.
4. Compare expected progress with trusted telemetry and device receipts.
5. Determine whether the mission is waiting, failed, executing, or indeterminate.

## Containment

- Prevent duplicate mission assignment.
- Do not manually force the mission into a terminal state.
- Do not issue a replacement physical command solely because a workflow timed out.
- Restrict conflicting ownership transitions until fencing is established.

## Recovery

1. Repair the workflow or dependency failure.
2. Confirm valid mission ownership and current fencing token.
3. Load durable workflow and mission state.
4. Reconcile pending events and external side effects.
5. Resolve ambiguous physical commands using trusted evidence.
6. Revalidate airspace, fleet readiness, and safety constraints.
7. Resume, replan, cancel, or escalate through an approved state transition.

## Closure

Verify a valid terminal or progressing state, consistent audit history, no conflicting owner, and an explicit record of unresolved restrictions.
