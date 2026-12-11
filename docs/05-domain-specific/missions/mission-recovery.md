# Mission Recovery

## 1. Purpose

Restore a mission workflow after service crashes, ownership loss, regional disruption, invalid state, or partial execution failure.

## 2. Recovery Triggers

- Mission owner crash or lease loss.
- Regional failover or restore.
- Stale or conflicting mission projections.
- Command timeout with an unknown outcome.
- Missing or delayed telemetry.
- Resource loss during execution.
- Interrupted reservation or planning workflow.

## 3. Recovery Preconditions

Confirm authoritative mission state, current ownership epoch, durable workflow checkpoint, active resource commitments, pending commands, and available physical evidence.

## 4. Recovery Workflow

1. Mark the mission as requiring recovery.
2. Prevent conflicting actions where needed.
3. Acquire valid ownership and establish a new fencing epoch.
4. Load durable mission, plan, command, and assignment records.
5. Reconcile external receipts and telemetry.
6. Revalidate resource eligibility and reservations.
7. Decide whether to resume, replan, pause, cancel, or escalate.
8. Record the recovery decision and evidence.
9. Resume only through the normal authorization and safety boundaries.

## 5. Restart Semantics

Do not infer that an interrupted workflow had no effect. A crash can occur after a remote service or physical device accepted a command but before the platform recorded the result.

## 6. Recovery Classes

- **Automatic:** deterministic recovery with complete evidence and approved rules.
- **Operator-assisted:** recovery requiring an authorized operational decision.
- **Restricted:** recovery cannot proceed until a safety, security, or data-integrity concern is resolved.

## 7. Retry Safety

Retries use the original logical operation identity where appropriate. A new command is created only after determining that it is valid and non-conflicting.

## 8. Audit and Observability

Track recovery trigger, time to ownership, unresolved commands, recovery duration, manual interventions, failed attempts, and final outcome.

## 9. Acceptance Criteria

- Recovery never bypasses ownership fencing.
- Restarts do not duplicate logical mission effects.
- Physical outcomes are reconciled before conflicting execution.
- Unresolved evidence remains visible.
- Every recovery path has a bounded, documented failure outcome.