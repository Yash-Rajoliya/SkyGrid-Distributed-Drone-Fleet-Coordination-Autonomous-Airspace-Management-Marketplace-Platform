# Temporary Restrictions

## 1. Purpose

Temporary Restrictions represent time-bounded limitations that may arise from emergency notices, events, weather, infrastructure issues, or authorized operational controls.

## 2. Restriction Record

Include restriction ID, issuing authority, source reference, geometry, altitude bounds, effective interval, severity/classification, ingestion time, expiry or review rule, version, and status.

## 3. Ingestion Workflow

1. Receive a source record through an authenticated integration.
2. Validate schema, issuer, provenance, geometry, time interval, and signature where supported.
3. Deduplicate using stable source identifiers and versions.
4. Quarantine invalid or conflicting data.
5. Persist the accepted version and audit metadata.
6. Publish an update event.
7. Identify affected reservations and missions.
8. Trigger reassessment under the relevant safety policy.

## 4. Effective Time and Freshness

Distinguish publication, source issue, ingestion, and effective times. A feed being recently polled does not prove that the source is complete or authoritative. Maintain source-health and completeness indicators where available.

## 5. Conflict Resolution

When sources disagree, use a documented jurisdiction-specific precedence policy. Do not resolve a conflict merely by choosing the most recently received record. Ambiguity affecting safety-critical operations must produce a conservative disposition and escalation.

## 6. Expiry

Expiry must be policy-driven. Missing expiry data does not automatically mean a restriction is permanent or safe to remove. Require explicit source rules or review workflows for records with indefinite validity.

## 7. Acceptance Criteria

- Invalid source records cannot become active restrictions.
- Duplicate ingestion does not duplicate logical restrictions.
- Material changes produce versioned events.
- Affected missions are reassessed within a defined, tested propagation objective.
- Source freshness and unresolved conflicts are observable.

## 8. Related Documents

- `dynamic-airspace.md`
- `airspace-zones.md`
- `airspace-reservation.md`