# Mission Reconciliation

## 1. Purpose

Resolve differences among mission intent, authoritative mission records, command history, telemetry, device receipts, and observed operational state.

## 2. Evidence Sources

- Mission and plan versions.
- Assignment and reservation records.
- Command ledger and sequence metadata.
- Gateway delivery receipts.
- Device acknowledgments where available.
- Telemetry observations and timestamps.
- Safety evaluation and policy records.
- Ownership lease and fencing history.

Each source has limitations. Evaluate freshness, provenance, ordering, and completeness.

## 3. Common Discrepancies

- Mission marked executing without current telemetry.
- Command dispatched but acknowledgment missing.
- Device state differs from the expected plan state.
- Duplicate or out-of-order telemetry.
- Owner changes while a command remains in flight.
- Restored database state predates a physical action.
- Completion event duplicated or delivered late.

## 4. Reconciliation Workflow

1. Detect and persist the discrepancy.
2. Prevent conflicting actions where necessary.
3. Collect evidence from authoritative owners and external interfaces.
4. Validate IDs, versions, timestamps, sequence, and data quality.
5. Apply deterministic reconciliation rules.
6. Escalate unresolved safety-critical cases.
7. Commit a versioned mission transition or retain an explicit unknown state.
8. Record the evidence, rule version, and actor.
9. Emit a durable reconciliation event.

## 5. Outcome Classification

Use explicit outcomes such as confirmed success, confirmed failure, partial completion, cancelled, and unknown. A timeout or missing event is not by itself proof of any physical outcome.

## 6. Automation Boundaries

Automate only cases with complete evidence and approved deterministic rules. Require human review when policy demands it or evidence cannot safely resolve a critical discrepancy.

## 7. Replay

Historical event replay is useful for rebuilding projections and investigating incidents. It must not automatically redispatch historical physical commands.

## 8. Acceptance Criteria

- Reconciliation is idempotent.
- Conflicting evidence is preserved and auditable.
- Unknown outcomes are not silently converted into success or failure.
- New commands require current authorization and safety checks.
- Reconciliation backlog and age are observable.