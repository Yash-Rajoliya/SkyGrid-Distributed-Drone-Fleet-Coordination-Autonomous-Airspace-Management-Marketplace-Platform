# Pilot Management

## 1. Purpose

Pilot Management maintains pilot identity references, certification evidence, availability, assignment eligibility, and operational authorization. It supports human-controlled and semi-autonomous operations while keeping pilot eligibility distinct from drone readiness and mission safety.

## 2. Responsibilities

- Maintain pilot profiles and organization affiliations.
- Track certifications, endorsements, restrictions, expiry, and verification status.
- Represent declared availability and scheduling conflicts.
- Evaluate eligibility for a requested operation and time window.
- Coordinate pilot assignment and release.
- Publish certification, availability, and assignment changes.
- Preserve auditable evidence of eligibility decisions.

## 3. Non-Responsibilities

Pilot Management does not independently:
- Certify the airworthiness or readiness of a drone.
- Reserve airspace.
- Authorize a mission outside the pilot's permitted scope.
- Override emergency procedures or deterministic safety rules.
- Assume that a scheduled pilot is currently connected or capable of taking over.

## 4. Core Entities

| Entity | Purpose |
|---|---|
| Pilot | Stable pilot record and organizational affiliation |
| PilotCredential | Certification or qualification evidence |
| PilotAvailability | Time-bounded availability declaration |
| PilotAssignment | Relationship between pilot and mission/control duty |
| PilotEligibilityDecision | Versioned decision with reasons and evidence |
| PilotRestriction | Suspension, limitation, or operational condition |

## 5. Operating Modes

- **Human-controlled:** an authorized pilot directly controls the applicable operational functions.
- **Semi-autonomous:** automation performs bounded tasks while a qualified pilot supervises and can intervene according to the approved operating model.
- **Fully autonomous:** the system operates without continuous pilot input, but only within its authorized operating envelope and applicable oversight requirements.

Mode selection does not bypass airspace constraints, drone capability requirements, authorization, command integrity, or safety validation. Where a pilot or remote supervisor is legally or operationally required, the mission cannot proceed without the required assignment and readiness.

## 6. Eligibility

Eligibility is evaluated for a specific mission, region, time window, operating mode, drone class, and required duties. The decision considers credential validity, endorsements, restrictions, duty limits where applicable, availability, conflicts, organizational authorization, and required control capabilities.

A cached eligibility result is advisory if its evidence may have changed. Final assignment and activation revalidate authoritative records.

## 7. Assignment Lifecycle

A pilot assignment is requested, validated, reserved, confirmed, activated, and eventually released or cancelled. Assignment changes are versioned and idempotent. Conflicting assignments must be prevented by authoritative scheduling constraints.

## 8. Regional Ownership and Integration

The owning region stores authoritative operational assignment and availability data according to the platform's regional data-ownership policy. Cross-region pilot use requires an explicit, auditable coordination workflow rather than dual authoritative writers.

Representative events:
- `pilot.registered`
- `pilot.credential_verified`
- `pilot.certification_changed`
- `pilot.availability_changed`
- `pilot.assignment_confirmed`
- `pilot.assignment_released`
- `pilot.restriction_changed`

## 9. Privacy and Security

Collect only data necessary for eligibility and operations. Restrict access to personal and certification information. Protect evidence documents and audit their access. Do not expose sensitive pilot details through general fleet-discovery APIs.

## 10. Acceptance Criteria

- Expired, revoked, or unverified required certifications fail eligibility.
- Availability and assignment conflicts are checked at commit time.
- Pilot assignment is not confused with command authorization.
- Takeover readiness is verified separately from nominal scheduling.
- Eligibility decisions preserve evidence, policy version, and reasons.

## 11. Related Documents

- `pilot-certification.md`
- `pilot-assignment.md`
- `pilot-availability.md`
- `pilot-authorization.md`
- `../fleet-management/fleet-capacity.md`
- `../airspace/airspace-management.md`