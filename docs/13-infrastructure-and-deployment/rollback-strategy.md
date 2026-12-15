# Rollback Strategy

## 1. Purpose

Define how to stop a faulty release and restore a known-safe application or infrastructure state.

## 2. Rollback Classes

- Application artifact rollback.
- Configuration rollback.
- Traffic-routing rollback.
- Infrastructure rollback.
- Database recovery or forward fix.
- Model or prompt version rollback.

These actions have different reversibility and data implications.

## 3. Decision Inputs

Consider the failure's severity, affected regions, safety impact, data integrity, compatibility, in-flight operations and whether the prior version can operate safely against the current schema.

## 4. Application Rollback

Deploy the last known-good immutable artifact when compatible. Verify service health and critical workflows rather than relying only on successful pod startup.

## 5. Configuration Rollback

Restore a validated configuration version. Do not revert durable operational facts or reuse expired credentials. Policy rollback must follow the relevant approval and audit requirements.

## 6. Database Changes

Prefer expand-and-contract migrations that allow old and new application versions to coexist. Destructive changes may not be safely reversible; use a tested forward fix or database recovery plan where appropriate.

## 7. Physical Operations

An application rollback must not blindly resend or undo drone commands. Determine whether a command was submitted, accepted, executed or remains ambiguous. Use trusted receipts, telemetry and reconciliation.

## 8. Regional Rollback

Keep regional versions and ownership visible. Prevent stale workers from writing after an ownership transition. A region's rollback must not create duplicate ownership or divergent authoritative state.

## 9. Verification

After rollback, verify health, event lag, database consistency, mission ownership, command outcomes, audit evidence and external side effects.

## 10. Post-Incident Review

Record the trigger, timeline, decision, recovery steps, residual risk and prevention actions. Update automated release gates where the failure could have been detected earlier.