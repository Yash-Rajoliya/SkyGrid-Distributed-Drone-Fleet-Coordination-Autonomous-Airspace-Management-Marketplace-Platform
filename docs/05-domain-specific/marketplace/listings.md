# Marketplace Listings

## 1. Purpose

Listings describe services that eligible operators offer through the marketplace. A listing communicates commercial scope and discoverability; it is not a guarantee that a specific drone, pilot, route, or airspace slot is currently available.

## 2. Listing Model

A listing should include:

- Listing ID and operator organization ID.
- Service category and description.
- Supported mission types and payload capabilities.
- Geographic service area and owning region.
- Availability rules and lead-time requirements.
- Required pilot certifications and operator qualifications.
- Supported operating modes.
- Base pricing reference and charge model.
- Cancellation, refund, and service-level policies.
- Publication status, version, and effective timestamps.

Avoid placing secrets, sensitive credentials, or unnecessary personal data in listing content.

## 3. Lifecycle

Suggested states:

- DRAFT
- PENDING_REVIEW
- ACTIVE
- PAUSED
- SUSPENDED
- RETIRING
- ARCHIVED

Transitions must be validated and audited. A listing can be paused without deleting its historical orders or settlement records.

## 4. Publication Validation

Before activation, validate operator standing, supported service types, declared geographic coverage, pricing configuration, required certifications, and relevant platform policies.

A listing's declared coverage is a search filter, not authoritative airspace clearance.

## 5. Versioning

Material edits create a new listing version. Quotes and confirmed orders retain references to the applicable version so that later edits do not silently rewrite commercial commitments.

Define which changes affect existing quotes or bookings. Material eligibility or safety-related changes may require revalidation or suspension.

## 6. Discovery

Search can use service type, location, supported capabilities, price range, operator status, and customer constraints. Search indexes are derived projections; final eligibility and availability checks must query the authoritative owners.

## 7. Availability

A listing may publish coarse availability windows, but final booking requires fresh resource checks and authoritative reservation. Cached availability must not be used as proof of capacity.

## 8. Suspension and Removal

Suspension blocks new commercial commitments according to policy. Existing reservations must be evaluated for notification, cancellation, reassignment, refund, or operator review.

Archive records instead of deleting data needed for financial reconciliation, audit, or legal obligations.

## 9. Security

Only authorized operator representatives can modify listings for their organization. Validate ownership and authorization on every mutation, not just when the listing is first created.

## 10. Events

Representative events include `ListingPublished`, `ListingUpdated`, `ListingPaused`, `ListingSuspended`, and `ListingArchived`. Events carry stable IDs, entity versions, timestamps, region, and schema version.

## 11. Acceptance Criteria

- Invalid or ineligible listings cannot become active.
- Concurrent updates cannot silently overwrite one another.
- Historical orders retain their original listing-version reference.
- Search results clearly distinguish declared availability from confirmed availability.
- Suspension has a defined effect on new and existing reservations.