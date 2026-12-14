# Event Replay

## 1. Purpose

Event replay reprocesses retained events to rebuild projections, recover from defects, validate changes, or investigate historical behavior.

Replay must distinguish rebuilding derived state from repeating external side effects. The former may be safe under controlled conditions; the latter requires explicit idempotency and reconciliation.

## 2. Replay use cases

- Rebuild a read model or analytical projection.
- Reprocess events after a consumer defect is corrected.
- Validate a new consumer against historical traffic.
- Investigate an incident.
- Recover a projection after data loss.
- Reconstruct a timeline from retained events and audit evidence.

## 3. Replay modes

### Projection rebuild

Build a separate projection from retained events, validate completeness and consistency, then switch reads to the rebuilt projection using a controlled cutover.

### Shadow replay

Process historical events into an isolated output for comparison. External side effects and physical commands must be disabled.

### Targeted remediation

Replay a bounded subset after a reviewed fix. The scope, event IDs, time range, target consumer, and expected effects must be recorded.

### Audit reconstruction

Read retained records without changing authoritative domain state. This mode must remain read-only.

## 4. Replay controls

Every replay run defines:

- Unique replay-run ID and accountable operator or automation identity.
- Source topics, partitions, offsets, and time bounds.
- Schema and consumer versions.
- Target output or isolated environment.
- Allowed side effects.
- Deduplication behavior.
- Rate limits and resource limits.
- Stop conditions and rollback/cutover plan.
- Validation criteria and evidence location.

## 5. Safety boundary

A replay process must not directly resend historical physical commands. For any workflow that could eventually consider a new command, the current state must be reconciled and the command re-evaluated under current ownership, authorization, expiry, and safety policy.

Historical approval is not current approval. Historical airspace, weather, battery, or mission data must not be treated as current operational state.

## 6. Ordering and completeness

Replay must preserve the ordering required by the target projection. If the source history has expired, gaps, or cross-region reordering, the replay must report those limitations rather than silently presenting a complete result.

A projection rebuild should record its source watermark and the point at which it catches up with live events.

## 7. Rate limiting

Replay should use bounded concurrency and rate limits to protect production brokers and dependencies. Replay traffic may require separate consumer groups or isolated topics. It must not starve live safety-critical processing.

## 8. Verification

Validate event counts, aggregate versions, projection invariants, duplicate behavior, expected side effects, and divergence from the prior projection. For financial or mission-critical data, reconciliation is required before cutover.

## 9. Audit

Record who initiated the replay, why, scope, tool version, approvals, start/end time, errors, output destination, validation result, and any follow-up action.

## 10. Completion criteria

A replay is complete only when its output is validated, gaps are documented, side effects are reconciled, and the replay record is closed by the designated owner.