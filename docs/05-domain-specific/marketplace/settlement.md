# Settlement

## 1. Purpose

Calculate and record amounts payable to operators and other eligible marketplace participants after applying the approved commercial agreement, fees, refunds, adjustments, and fulfillment rules.

Settlement is distinct from payment collection: customer funds may be captured before an operator becomes eligible for payout.

## 2. Settlement Inputs

- Order and accepted quote.
- Listing and contract version.
- Verified fulfillment or cancellation outcome.
- Captured payment and refund records.
- Platform and operator fee rules.
- Taxes and required deductions.
- Chargebacks, disputes, and approved adjustments.
- Payout eligibility and destination reference.

Each input must be authoritative for its domain and have traceable provenance.

## 3. Settlement Model

A settlement batch contains settlement records and line items. Each line item records its source, currency, calculation rule, amount, and adjustment relationship.

Do not overwrite a previously finalized settlement to reflect a later event. Create an auditable adjustment or reversal.

## 4. Eligibility

Settlement eligibility must be evaluated according to the commercial contract and required fulfillment evidence. Payment capture alone does not prove that the service was completed.

When a mission outcome is unknown or under investigation, apply the configured hold, partial-settlement, or review policy.

## 5. Calculation

A conceptual model is:

`operator_payable = eligible_gross - operator_fees - approved_deductions - applicable_refunds`

The formula is illustrative. Actual terms, taxes, rounding, and fee allocation must be defined in the governing contract and policy.

All calculations use decimal-safe monetary arithmetic and explicit currency handling.

## 6. Workflow

1. Identify orders eligible for settlement.
2. Gather payment, fulfillment, and contract evidence.
3. Calculate settlement lines.
4. Validate totals, currencies, and policy.
5. Persist a versioned settlement batch.
6. Approve according to configured controls.
7. Submit payout instructions using idempotency keys.
8. Record provider outcomes.
9. Reconcile payout reports.
10. Create adjustments for subsequent disputes or corrections.

## 7. Payout Idempotency

A retry of a payout request must reuse the original logical payout identity. If the provider outcome is uncertain, query or reconcile it before creating a new payout instruction.

## 8. Separation of Duties

Where required by risk policy, settlement preparation, approval, and payout execution must be separated. Administrative adjustments require authorization and an audit reason.

## 9. Disputes and Adjustments

Disputes, chargebacks, refunds, and corrections create new adjustment records linked to the original settlement. Preserve the original record and its evidence.

## 10. Events and Reconciliation

Representative events include `SettlementCalculated`, `SettlementApproved`, `PayoutRequested`, `PayoutCompleted`, `PayoutFailed`, and `SettlementAdjusted`.

Reconcile internal records with provider statements and report aged discrepancies.

## 11. Acceptance Criteria

- Settlement totals are reproducible from stored inputs and policy versions.
- A payout retry cannot create a duplicate logical payout.
- Unknown fulfillment outcomes follow an explicit policy.
- Corrections preserve the original settlement history.
- Reconciliation discrepancies are visible, owned, and tracked to resolution.