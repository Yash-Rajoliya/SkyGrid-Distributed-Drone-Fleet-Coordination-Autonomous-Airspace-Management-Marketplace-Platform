# Airspace State Machine

## 1. Purpose

The Airspace State Machine defines lifecycle transitions for zones, corridors, restrictions, and reservations. These entities have different meanings and should not share one undifferentiated status field.

## 2. Zone and Corridor States

Suggested states are:
- `DRAFT`
- `UNDER_REVIEW`
- `APPROVED`
- `SCHEDULED`
- `ACTIVE`
- `RESTRICTED`
- `SUSPENDED`
- `RETIRED`

Transitions require authorized actors or validated source updates, effective-time checks, version increments, and audit evidence.

## 3. Restriction States

Suggested restriction states are `RECEIVED`, `VALIDATING`, `ACCEPTED`, `SCHEDULED`, `ACTIVE`, `EXPIRED`, `REJECTED`, and `SUPERSEDED`. Expiry is governed by source semantics and policy. A restriction must not disappear merely because an ingestion worker fails.

## 4. Reservation States

Reservation transitions are defined in `airspace-reservation.md`. A confirmed reservation may become suspended or require reassessment when applicable constraints change. It must not be silently treated as valid under a superseded route or policy version.

## 5. Transition Invariants

- Every accepted transition is versioned and auditable.
- Invalid transitions are rejected.
- Effective time is separate from record creation time.
- Retired or suspended resources are excluded according to policy.
- State changes do not imply physical drone movement.
- Safety-critical changes trigger the appropriate mission reassessment.

## 6. Concurrency and Recovery

Use expected-version checks or equivalent conditional updates. Recovery workers must reload authoritative state and handle duplicate events idempotently. Reconciliation resolves uncertain transitions after outages.

## 7. Acceptance Criteria

- Each entity type has a documented transition table.
- State, effective time, and version are independently represented.
- Concurrent updates cannot silently overwrite one another.
- Historical decisions can identify the relevant entity and policy versions.

## 8. Related Documents

- `airspace-management.md`
- `temporary-restrictions.md`
- `airspace-reservation.md`
- `dynamic-airspace.md`