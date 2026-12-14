
# API Deprecation

## 1. Overview

API Deprecation defines the controlled process for announcing, migrating, and retiring API endpoints, fields, and contract versions.

Deprecation provides consumers with a predictable migration path while allowing the platform to remove obsolete interfaces safely.

Deprecation is distinct from immediate security revocation or emergency service shutdown.

## 2. Objectives

- Avoid unexpected API disruption.
- Identify affected consumers.
- Communicate changes clearly.
- Provide migration guidance.
- Measure migration progress.
- Retire obsolete contracts safely.
- Preserve operational and audit records.

## 3. Deprecation Triggers

An API may be considered for deprecation when:

- A newer version replaces it.
- A resource or workflow is discontinued.
- A contract is no longer aligned with domain ownership.
- A security or compliance requirement requires replacement.
- An integration is no longer supported.
- A legacy interface creates unacceptable operational complexity.

## 4. Deprecation Lifecycle

`ACTIVE → DEPRECATION_ANNOUNCED → SUNSET_SCHEDULED → SUNSET → RETIRED`

An emergency security response may require a different sequence, including immediate restriction or revocation.

## 5. Impact Assessment

Before announcing deprecation, identify:

- Endpoint and field usage.
- Known consumers.
- Partner dependencies.
- Authentication requirements.
- Traffic volume.
- Business-critical workflows.
- Regional dependencies.
- Migration complexity.
- Replacement interface availability.

Unknown consumers must be treated as a migration risk.

## 6. Deprecation Announcement

The announcement should include:

- Deprecated API or field.
- Owning service.
- Reason for deprecation.
- Replacement API.
- Migration instructions.
- Effective deprecation date.
- Planned sunset date, if approved.
- Support contact or escalation path.
- Known compatibility differences.

## 7. Migration Strategy

A migration plan should provide:

1. Replacement contract documentation.
2. Consumer-specific migration guidance.
3. Test environment availability.
4. Contract compatibility checks.
5. Consumer migration tracking.
6. Production validation.
7. Final retirement approval.

Where appropriate, old and replacement interfaces may coexist during migration.

## 8. Sunset Readiness

Before disabling an API, verify:

- Consumer inventory is reviewed.
- Required consumers have migrated.
- Traffic has been monitored.
- Replacement interfaces are operational.
- Outstanding exceptions are approved.
- Support and rollback plans are documented.

A sunset date must not be treated as proof that all consumers have migrated.

## 9. Security-Driven Retirement

If an API presents an active security risk, access may be restricted before the normal migration period ends.

The response should:

- Assess exposure.
- Restrict affected operations.
- Notify impacted stakeholders.
- Preserve relevant audit evidence.
- Provide an approved replacement or mitigation.
- Record the emergency decision.

## 10. Observability

Track:

- Deprecated endpoint traffic.
- Requests by consumer.
- Migration completion.
- Sunset readiness.
- Consumer failures after migration.
- Legacy API error rates.

## 11. Testing

- Deprecation header tests.
- Migration compatibility tests.
- Sunset behavior tests.
- Consumer notification tests.
- Access restriction tests.
- Emergency retirement tests.

## 12. Design Principles

- Deprecation is communicated, not silently introduced.
- Consumers are identified and tracked.
- Migration guidance is actionable.
- Sunset decisions are evidence-based.
- Security emergencies may override normal timelines.
