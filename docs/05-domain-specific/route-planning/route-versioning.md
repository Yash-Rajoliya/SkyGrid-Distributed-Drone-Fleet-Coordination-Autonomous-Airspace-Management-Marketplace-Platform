
# Route Versioning

## 1. Purpose

Route versioning preserves the history, provenance, and lifecycle of candidate and selected routes.

It enables safe replanning, reproducible investigations, controlled rollout, and reconciliation between planned and observed mission execution.

## 2. Version Model

Each route version should contain:

- Route identifier and version.
- Mission identifier.
- Parent or superseded route version.
- Ordered trajectory segments.
- Creation time and planner identity.
- Planner and model versions.
- Constraint and policy versions.
- Airspace and reservation references.
- Weather and battery input references.
- Feasibility status.
- Selection and activation metadata.

## 3. Immutability

A published route version is immutable.

A change in geometry, timing, assumptions, constraints, or planning output creates a new version.

Metadata describing later lifecycle transitions may be recorded separately without rewriting the route definition.

## 4. Lifecycle

Typical lifecycle:

`DRAFT → COMPUTING → CANDIDATE → VALIDATING → FEASIBLE / INFEASIBLE / INDETERMINATE → SELECTED → ACTIVE → SUPERSEDED / EXPIRED`

Actual execution state remains a mission concern and must not be inferred from route lifecycle alone.

## 5. Activation

Before activating a new route version, the mission orchestrator must:

- Verify mission ownership and fencing.
- Reconcile pending or ambiguous commands.
- Confirm relevant reservation and resource versions.
- Revalidate airspace, weather, battery, and safety constraints.
- Preserve the command sequence and audit trail.

## 6. Reproducibility

The system should preserve sufficient input references and model metadata to reproduce or explain a planning result.

Reproduction does not mean that an old route is still operationally valid. Current authoritative state must be re-evaluated.

## 7. Storage and Events

Route definitions and lifecycle metadata are stored in the designated durable system. Route-created, route-selected, route-superseded, and route-expired events may be published through the regional event architecture.

Consumers must be idempotent and validate route version ordering.

## 8. Testing

Test concurrent version creation, stale activation, duplicate events, supersession, expiry, recovery, and historical reconstruction.
