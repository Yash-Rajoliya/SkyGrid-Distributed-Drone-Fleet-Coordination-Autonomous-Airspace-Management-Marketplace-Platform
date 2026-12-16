# Saga Pattern

## 1. Purpose

A saga coordinates a business transaction spanning multiple services that cannot participate in one atomic database transaction.

Each participant commits a local transaction. The saga records progress and invokes compensating actions when a later step cannot complete or the business process is cancelled.

## 2. Core concepts

- **Local transaction:** Atomic state change within one service's data boundary.
- **Forward action:** Step that advances the business process.
- **Compensation:** A new business action that counteracts a prior effect where possible.
- **Saga coordinator:** Persists and advances the multi-service process.
- **Participant:** Service that owns a local transaction and its invariants.
- **Reconciliation:** Process that resolves uncertain outcomes or discrepancies.

Compensation is not database rollback. An external action may be irreversible or only partially reversible.

## 3. Example: marketplace reservation and mission preparation

A simplified saga might:

1. Validate the reservation request.
2. Place a temporary resource hold.
3. Record payment authorization, if required.
4. Validate mission eligibility and regional capacity.
5. Commit the reservation.
6. Release the temporary hold or void authorization if a later step fails, according to provider and business policy.

The exact sequence depends on product rules and provider contracts. Payment capture, authorization, refund, reservation, and flight authorization remain distinct concepts.

## 4. Compensation design

For every forward action, document:

- Whether it has a compensating action.
- Whether compensation is idempotent.
- Preconditions and expiry.
- External provider dependencies.
- Expected terminal outcomes.
- Behavior when compensation times out.
- Manual intervention and reconciliation path.

A compensation may fail. The saga must persist that failure and avoid claiming the entire transaction is cleanly rolled back.

## 5. Ordering and durability

Persist saga state before invoking a side effect where needed to recover intent. Record participant outcomes before progressing to dependent steps. Use idempotency keys to protect duplicate delivery and retries.

## 6. Irreversible effects

Examples include a payment already settled, a notification already delivered, or a physical command already executed. These cannot necessarily be undone. Use a follow-up corrective business action or reconciliation instead of pretending the original action was reversed.

## 7. Mission safety

A saga may coordinate mission preparation, resource allocation, and operational records. It cannot compensate for a physical flight by simply restoring a previous database state.

If a drone may already have acted, the workflow must inspect trusted command receipts and telemetry, reconcile the physical state, and apply current safety procedures before any further command is considered.

## 8. Failure handling

When a participant outcome is uncertain, do not immediately repeat a non-idempotent operation or execute compensation that assumes the action failed. Resolve uncertainty through provider status, durable receipts, or domain reconciliation.

## 9. Observability and audit

Track saga ID, participant, step, attempt, outcome, compensation state, and reconciliation status. Restrict sensitive payload access and retain the evidence required by business and regulatory policy.

## 10. Testing

Test failure after each forward action, duplicate messages, compensation failure, participant outage, provider timeout, and recovery after coordinator restart.