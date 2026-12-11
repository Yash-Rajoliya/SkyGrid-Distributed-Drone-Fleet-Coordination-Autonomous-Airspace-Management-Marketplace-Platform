# Payments

## 1. Purpose

Manage payment authorization, capture, refunds, provider callbacks, and reconciliation for marketplace orders.

## 2. Payment Boundary

The platform stores payment intent and transaction metadata. A payment provider remains authoritative for its own authorization, capture, refund, and dispute outcomes.

A local success response is not a substitute for a verified provider outcome.

## 3. Core Records

- PaymentIntent
- PaymentAttempt
- ProviderTransaction
- PaymentAuthorization
- Capture
- Refund
- ProviderWebhookReceipt
- PaymentReconciliationRecord

Store provider references and tokenized payment methods as appropriate. Avoid storing raw cardholder data unless explicitly required and compliant.

## 4. Lifecycle

A payment intent may progress through states such as `CREATED`, `REQUIRES_ACTION`, `AUTHORIZED`, `CAPTURE_PENDING`, `CAPTURED`, `PARTIALLY_REFUNDED`, `REFUNDED`, `FAILED`, `CANCELLED`, or `UNKNOWN`.

Actual provider states must be mapped to a documented internal state machine without discarding uncertainty.

## 5. Authorization and Capture

Authorization reserves funds according to provider rules. Capture requests collection of funds. They are separate operations and may fail independently.

Capture timing should follow the approved commercial policy, such as at confirmation, service start, or fulfillment. The policy must define how cancellations and partial completion are handled.

## 6. Idempotency

Every provider operation uses a stable idempotency key where supported. Repeated capture or refund requests must resolve to the same logical operation rather than duplicate the financial effect.

## 7. Webhooks

Webhook handlers must verify signatures, validate event provenance, deduplicate provider event IDs, and persist receipts before acknowledging successful processing.

Handle out-of-order and delayed callbacks. When a callback conflicts with the local state, query the provider or initiate reconciliation instead of blindly applying a transition.

## 8. Timeouts and Unknown Outcomes

A timeout does not prove that the provider rejected the operation. Mark the attempt as unknown, inspect its idempotency key and provider reference, and reconcile before issuing a conflicting operation.

## 9. Refunds and Cancellation

Refund eligibility derives from the applicable contract and order state. Record the reason, amount, currency, provider reference, and resulting state. Partial refunds must not exceed the refundable balance.

## 10. Security

Use least-privilege provider credentials, secret rotation, webhook signature verification, restricted administrative access, and audit logging. Never expose provider secrets to clients.

## 11. Reconciliation

Compare internal payment records with provider reports and callbacks. Investigate missing captures, duplicate-looking attempts, refund discrepancies, and long-lived unknown states.

## 12. Acceptance Criteria

- Duplicate callbacks do not duplicate financial transitions.
- Provider timeouts result in explicit uncertainty and reconciliation.
- Refund totals respect currency and refundable-balance constraints.
- Every financial state change is traceable to an authenticated event or authorized action.