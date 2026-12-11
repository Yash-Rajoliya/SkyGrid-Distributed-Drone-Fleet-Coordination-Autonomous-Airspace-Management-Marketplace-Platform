# Pricing

## 1. Purpose

Define deterministic, explainable quote generation for marketplace services.

## 2. Pricing Inputs

Pricing may consider:

- Listing and pricing-rule version.
- Service type and requested scope.
- Estimated duration, distance, and workload.
- Approved operator-specific rates.
- Time window and service options.
- Taxes, platform fees, and disclosed surcharges.
- Discounts and contractual terms.
- Dynamic-pricing adjustment, when enabled.

Each input must have a source and validity policy.

## 3. Quote Calculation

A conceptual pricing model is:

`total = base_charge + usage_charges + approved_surcharges + taxes - discounts`

The exact formula depends on the listing's charge model. Currency rounding, tax calculation, fee allocation, and discount ordering must be defined centrally and tested.

## 4. Quote Record

A quote should persist:

- Quote ID and customer/tenant scope.
- Listing and listing-version ID.
- Input snapshot or stable references.
- Pricing-rule and dynamic-pricing policy versions.
- Currency and line items.
- Total and fee breakdown.
- Creation time and expiry.
- Eligibility and assumptions.
- Quote status.

Recomputing a quote later must not mutate the original quote.

## 5. Quote Lifecycle

Suggested states: `DRAFT`, `VALID`, `ACCEPTED`, `EXPIRED`, `WITHDRAWN`, and `SUPERSEDED`.

An accepted quote becomes a commercial commitment according to the terms presented to the customer. It still does not guarantee successful physical execution.

## 6. Currency and Rounding

Use decimal-safe monetary representations, never binary floating-point for authoritative financial totals. Define currency precision and rounding rules consistently across quote, payment, refund, invoice, and settlement records.

## 7. Revalidation

At acceptance, verify quote expiry, listing eligibility, applicable policy versions, and any conditions required by the commercial contract. If a quote depends on a temporary resource hold, verify the hold independently.

Do not silently reprice an accepted quote. Use an explicit amendment or new quote workflow.

## 8. Explainability

Persist a compact explanation of price components, applied rules, and dynamic adjustment. Do not expose confidential operator data or sensitive signals to unauthorized customers.

## 9. Abuse Prevention

Protect quote APIs with authentication, rate limits, request validation, tenant quotas, and safeguards against repeated quote generation used to infer confidential capacity or pricing behavior.

## 10. Events

Representative events include `QuoteCreated`, `QuoteAccepted`, `QuoteExpired`, and `QuoteWithdrawn`.

## 11. Acceptance Criteria

- Identical inputs and the same policy versions yield reproducible results.
- Quote expiry and acceptance races are resolved transactionally.
- Money calculations use deterministic decimal arithmetic.
- Customer-visible totals match payment and settlement breakdowns.
- Historical quotes remain auditable after pricing-rule changes.