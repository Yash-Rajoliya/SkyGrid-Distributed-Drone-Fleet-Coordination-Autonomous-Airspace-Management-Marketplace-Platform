
# Data Reconciliation After Recovery

## Purpose

Resolve differences between restored databases, event logs, caches, analytics projections, and evidence from physical drone operations.

## Source-of-Truth Rules

- PostgreSQL/PostGIS authoritative records govern their owned transactional domains.
- Kafka records are evidence of published events, subject to producer and consumer guarantees.
- Redis is a projection or ephemeral state store unless a specific data contract explicitly assigns otherwise.
- S3 may contain historical telemetry, receipts, and backup artifacts with defined provenance.
- OpenSearch is a derived analytics projection.
- Trusted device acknowledgements and telemetry provide evidence of physical outcomes, but their validity and freshness must be evaluated.

No single store is automatically authoritative for every field.

## Reconciliation Categories

1. Missing authoritative records
2. Duplicate or out-of-order events
3. Consumer offsets ahead of or behind committed effects
4. Stale or conflicting cache entries
5. Divergent mission states
6. Reservations or payments with uncertain external outcomes
7. Commands with missing acknowledgements
8. Conflicting regional ownership records
9. Missing or stale airspace and weather inputs

## Procedure

1. Freeze conflicting writes where necessary.
2. Capture the recovery point and available evidence.
3. Compare durable records by stable identifiers, versions, event IDs, and timestamps.
4. Validate event provenance and schema compatibility.
5. Rebuild derived projections from a known checkpoint.
6. Identify external side effects and query their authoritative receipts.
7. Reconcile each in-flight mission and command individually.
8. Assign unresolved cases an explicit state and owner.
9. Apply only approved, idempotent corrections.
10. Record the decision, evidence, actor, and resulting version.

## Physical Command Rule

If a command may have reached a drone but its result is unknown, do not resend it automatically. Use command identifiers, sequence numbers, device receipts, and trusted telemetry to establish the outcome. If evidence is insufficient, preserve the indeterminate state and escalate.

## Exit Criteria

All high-criticality discrepancies are resolved or explicitly contained; derived state is consistent with authoritative records; unresolved cases have owners; and safety-sensitive actions remain blocked where evidence is insufficient.
