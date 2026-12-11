# Marketplace Architecture

## 1. Purpose

The marketplace connects customers who need drone-enabled services with eligible operators, fleets, pilots, and available operational capacity. It supports service discovery, listings, quote generation, pricing, reservations, payment collection, and settlement.

The marketplace is a commercial coordination domain. It does not replace fleet management, airspace management, mission orchestration, or the safety system.

## 2. Design Principles

- **Commercial intent is separate from flight authority.** A paid order does not authorize a flight.
- **Eligibility before offer.** Listings must reference eligible services, capabilities, and operating regions.
- **Explicit commitments.** Quotes, reservations, payment authorizations, captures, refunds, and settlements have distinct states.
- **Versioned pricing.** Every accepted quote records the pricing inputs and rules used.
- **Idempotent financial operations.** Repeated requests must not create duplicate charges or payouts.
- **Regional ownership.** Commercial records that coordinate physical operations must have an explicit owning region.
- **Auditable decisions.** Pricing changes, booking changes, payment transitions, and settlement adjustments must be traceable.
- **Event-driven integration.** Domain events propagate changes to downstream consumers without assuming global transactions.

## 3. Core Components

### Marketplace API

Authenticates callers, applies tenant quotas, validates requests, and routes operations to the relevant domain owner.

### Listing Service

Manages service offers, supported payloads, service areas, availability declarations, operator requirements, and listing lifecycle.

### Pricing Service

Calculates quotes from versioned base rates, distance or duration estimates, service options, and applicable fees.

### Dynamic Pricing Engine

Produces bounded price recommendations using demand, capacity, time, and other approved signals. Recommendations are subject to policy validation before becoming customer-visible prices.

### Reservation Service

Coordinates temporary holds and confirmed bookings. It delegates authoritative resource allocation to the relevant fleet, pilot, and airspace owners.

### Payment Service

Integrates with payment providers and records provider references, authorization/capture/refund states, and reconciliation outcomes.

### Settlement Service

Calculates amounts owed to operators and other parties, applies approved fees and adjustments, and creates auditable payout instructions.

### Event Integration

Publishes durable domain events using transactional outbox or equivalent reliable publication patterns. Consumers are idempotent and tolerate duplicate delivery.

## 4. Principal Entities

- Listing
- ListingVersion
- PriceRule
- Quote
- Reservation
- ReservationResource
- Order
- PaymentAttempt
- Refund
- Settlement
- SettlementLine
- Payout
- PricingDecision
- MarketplaceAuditRecord

The canonical entity definitions and constraints must be aligned with the shared data model and database migrations.

## 5. Typical Workflow

1. An operator publishes a listing.
2. The platform validates service scope, operator eligibility, supported capabilities, and geographic coverage.
3. A customer searches and requests a quote.
4. The pricing service creates a versioned quote with an expiry.
5. The customer accepts the quote.
6. The reservation workflow acquires required resource commitments.
7. Payment is authorized according to the configured commercial policy.
8. The order is committed and the mission workflow is requested.
9. Mission orchestration independently validates operational prerequisites.
10. Execution outcomes drive completion, cancellation, refund, and settlement workflows.

The exact ordering of payment authorization and resource holds depends on the selected payment and reservation policy. Every ordering must define compensation for partial failure.

## 6. Consistency Boundaries

The marketplace database owns its commercial records. Fleet, pilot, airspace, mission, and payment-provider systems retain authority over their respective records and outcomes.

A distributed workflow may span several independent transactions. Use durable workflow state, idempotency keys, outbox events, time-bounded holds, and compensating actions rather than assuming a cross-service ACID transaction.

## 7. Pricing Controls

Dynamic pricing must use approved features, bounded adjustments, explicit floors and ceilings, policy versions, and explainable decision records. Stale capacity or demand signals must not be treated as current truth.

Pricing algorithms cannot alter safety constraints, regulatory requirements, or authorization decisions.

## 8. Security and Compliance

Enforce tenant isolation, least-privilege service identities, encrypted communications, secret management, payment-provider tokenization, access-controlled audit records, and jurisdiction-specific data handling.

Do not store raw payment-card data unless the platform is explicitly designed and certified for that responsibility. Prefer a compliant payment provider and tokenized references.

## 9. Reliability

The system must handle provider timeouts, duplicate callbacks, delayed events, reservation expiry, partial workflow failure, and regional degradation. Financial reconciliation must detect discrepancies rather than silently assume success.

## 10. Observability

Monitor listing eligibility failures, quote latency, reservation conflicts, hold expiry, payment authorization/capture failures, refund backlog, settlement discrepancies, and workflow age.

## 11. Non-Goals

The marketplace does not directly command drones, guarantee resource availability from a cached view, determine flight safety, or equate successful payment with mission completion.