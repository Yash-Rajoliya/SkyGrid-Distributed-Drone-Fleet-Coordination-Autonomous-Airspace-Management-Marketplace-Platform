# Marketplace Workflow

## 1. Purpose

Define the end-to-end workflow from service discovery through reservation, mission execution, payment completion, and settlement.

## 2. Workflow Principles

- Persist durable progress at each cross-service boundary.
- Use stable workflow, order, reservation, payment, and command identifiers.
- Treat downstream events as potentially duplicated or delayed.
- Use compensating actions for independently committed operations.
- Preserve unknown states until evidence resolves them.
- Revalidate operational conditions before physical execution.

## 3. Main Workflow

### Stage A — Discovery and quote

1. Customer searches active listings.
2. Search returns candidate listings from derived indexes.
3. Listing and operator eligibility are verified.
4. Pricing calculates a versioned quote.
5. The quote is returned with its expiry and commercial terms.

### Stage B — Reservation

1. Customer accepts the quote.
2. Reservation service validates the quote and customer authorization.
3. Required resources are held by their authoritative owners.
4. Payment authorization is performed according to policy.
5. The order and reservation are committed.
6. Failure triggers the defined compensation workflow.

### Stage C — Mission handoff

1. Marketplace requests mission creation using a stable correlation ID.
2. Mission service validates the request schema and tenant scope.
3. Mission orchestration checks drone, pilot, airspace, resource, and policy prerequisites.
4. The mission is accepted, rejected, or left pending for explicit resolution.
5. The marketplace receives the authoritative mission reference and status.

### Stage D — Execution and completion

1. Mission orchestration owns execution state.
2. Command dispatch uses ownership fencing, idempotency, expiry, sequencing, authorization, and deterministic safety checks.
3. Telemetry and receipts provide evidence of physical outcomes.
4. Mission reconciliation determines completion, partial completion, failure, or uncertainty.
5. Commercial fulfillment policy evaluates the verified outcome.

### Stage E — Payment and settlement

1. Payment capture follows the configured policy.
2. Refund or adjustment workflows handle eligible cancellations or failures.
3. Settlement calculates operator and platform amounts.
4. Payout instructions are submitted idempotently.
5. Provider reports are reconciled with internal records.

## 4. Compensation

Possible compensations include releasing resource holds, expiring reservations, voiding payment authorizations, issuing eligible refunds, cancelling an unstarted order, or requesting operator review.

Compensation is not necessarily a rollback. A completed external payment or physical action may require a separate compensating operation.

## 5. Event Correlation

Use a correlation ID across order, reservation, mission, payment, and settlement workflows. Each domain retains its own entity IDs, state machine, and authority.

## 6. Failure Handling

| Failure | Required behavior |
|---|---|
| Listing becomes ineligible | Reject new commitment or initiate policy-driven review |
| Resource hold fails | Retry safely or compensate successful holds |
| Payment outcome unknown | Reconcile provider state before conflicting action |
| Mission creation times out | Query by stable request identity before resubmitting |
| Mission outcome unknown | Preserve uncertainty and apply commercial review policy |
| Payout outcome unknown | Reconcile provider state before retrying |

## 7. Observability

Track end-to-end workflow age, stage duration, compensation failures, reservation conflicts, mission handoff latency, payment uncertainty, and settlement discrepancy age.

## 8. Acceptance Criteria

- Each workflow can resume after process restart.
- Duplicate events do not duplicate logical effects.
- No marketplace state transition bypasses the owning domain.
- Flight execution remains subject to independent safety validation.
- Financial and operational outcomes can be traced to the same order without conflating their states.