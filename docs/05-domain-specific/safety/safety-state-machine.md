# Safety State Machine

## 1. Purpose

The Safety State Machine models the status of a safety evaluation or safety-controlled operational condition. It prevents ambiguous transitions from being treated as successful authorization.

## 2. Evaluation States

- `NOT_EVALUATED`: no current evaluation exists.
- `EVALUATING`: required checks are in progress.
- `ALLOWED`: all required checks passed for a defined context.
- `DENIED`: at least one mandatory rule failed.
- `INDETERMINATE`: available evidence is insufficient.
- `REQUIRES_APPROVAL`: an authorized approval is outstanding.
- `EXPIRED`: the evaluation's validity has ended.
- `INVALIDATED`: a relevant input, policy, or version changed.
- `EMERGENCY`: an emergency condition governs the subject.
- `CLOSED`: the evaluation is no longer active.

## 3. Transition Rules

- `NOT_EVALUATED → EVALUATING` when a valid request begins.
- `EVALUATING → ALLOWED` only when all mandatory checks pass.
- `EVALUATING → DENIED` when a mandatory constraint fails.
- `EVALUATING → INDETERMINATE` when required evidence cannot be established.
- `EVALUATING → REQUIRES_APPROVAL` when policy requires an approver.
- `ALLOWED → EXPIRED` when the validity window ends.
- `ALLOWED → INVALIDATED` when a relevant input or version changes.
- Any applicable nonterminal state may transition to `EMERGENCY` when an emergency policy requires it.
- `DENIED`, `INDETERMINATE`, `EXPIRED`, or `INVALIDATED` may be reevaluated only through an explicit new evaluation.
- `EMERGENCY → CLOSED` requires the defined clearance procedure.

## 4. Safety Invariants

- `INDETERMINATE` is never equivalent to `ALLOWED`.
- An expired or invalidated decision cannot authorize new work.
- Approval cannot override a mandatory prohibition.
- Emergency state cannot be silently cleared.
- State transitions are versioned and audited.
- A safety decision is bound to its subject and evaluated context.

## 5. Persistence and Concurrency

Persist state transitions and decision evidence in the authoritative control plane. Use optimistic concurrency or an equivalent mechanism to prevent concurrent workers from applying incompatible transitions.

## 6. Recovery

After restart or regional recovery, reload durable state and reconcile it with current authoritative inputs. Do not reconstruct an `ALLOWED` state from an old cache entry alone.

## 7. Testing

Test legal and illegal transitions, duplicate events, stale evaluations, simultaneous emergency triggers, policy changes, and restart recovery.