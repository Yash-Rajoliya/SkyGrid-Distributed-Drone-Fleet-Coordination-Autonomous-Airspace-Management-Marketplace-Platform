
# Data Retention and Deletion

## 1. Overview

Retention and Deletion defines how platform data is retained, archived, anonymized, and securely deleted throughout its lifecycle.

Retention policies balance operational requirements, legal obligations, security needs, privacy principles, and recovery requirements.

## 2. Objectives

- Prevent unnecessary data retention.
- Meet applicable legal and contractual requirements.
- Preserve required operational and audit evidence.
- Support data-subject deletion requests.
- Protect archived information.
- Ensure deletion is verifiable.
- Coordinate deletion across distributed systems.

## 3. Data Lifecycle

Representative lifecycle:

`CREATED → ACTIVE → ARCHIVED → ELIGIBLE_FOR_DELETION → DELETED`

Additional states may include legal hold, deletion pending, deletion failed, and retention exception.

## 4. Retention Categories

| Data Category | Retention Considerations |
|---|---|
| User profiles | Account lifecycle and applicable privacy requirements. |
| Pilot certifications | Operational and regulatory evidence requirements. |
| Mission records | Safety, operational, and contractual requirements. |
| Telemetry | Operational analytics, investigation, and storage costs. |
| Airspace data | Source licensing and historical traceability. |
| Marketplace transactions | Financial and contractual obligations. |
| Security audit records | Security investigations and compliance requirements. |
| Application logs | Troubleshooting and security requirements. |
| Backups | Recovery objectives and backup lifecycle policy. |
| AI datasets | Purpose, consent or legal basis, provenance, and governance. |

Actual retention periods must be approved by data owners and legal or compliance stakeholders.

## 5. Retention Policy Metadata

Policies should identify:

- Data category.
- Data owner.
- Classification.
- Tenant and regional scope.
- Retention trigger.
- Retention duration.
- Legal or contractual basis.
- Archive destination.
- Deletion method.
- Exception conditions.

## 6. Retention Enforcement

Retention enforcement should operate across:

- PostgreSQL and PostGIS.
- Redis.
- Kafka.
- S3.
- OpenSearch.
- Backups and snapshots.
- Search indexes.
- Analytics datasets.
- Derived and replicated records.

Deletion from the primary database alone does not establish deletion from every storage system.

## 7. Deletion Workflow

A controlled deletion workflow should:

1. Receive an authorized deletion request or retention event.
2. Verify identity and authority.
3. Identify affected data and dependencies.
4. Check legal holds and retention exceptions.
5. Record the deletion operation.
6. Delete or anonymize eligible primary data.
7. Propagate deletion to derived stores.
8. Handle caches and indexes.
9. Apply backup expiration or approved backup-specific handling.
10. Verify completion.
11. Record the outcome.

## 8. Distributed Deletion

Deletion across distributed systems is asynchronous.

Each participating service should expose a trackable deletion outcome.

The workflow must distinguish:

- Deletion accepted.
- Deletion in progress.
- Deletion completed.
- Deletion partially completed.
- Deletion blocked by an approved exception.
- Deletion failed.

Unknown outcomes must be reconciled rather than reported as successful.

## 9. Backups and Archives

Backups may retain data beyond primary-system deletion according to an approved backup lifecycle.

Controls must define:

- Backup retention.
- Restoration handling.
- Expiration.
- Access restrictions.
- Encryption.
- Legal hold behavior.

Restoration procedures must prevent already-expired or deleted records from being unintentionally reintroduced into active systems.

## 10. Legal Holds and Exceptions

Where data must be preserved for legal, regulatory, safety, or investigation purposes:

- Record the reason.
- Identify the data scope.
- Assign an owner.
- Restrict access.
- Define review conditions.
- Release the hold when authorized.

## 11. Audit Evidence

Retain minimal evidence of deletion operations, including:

- Request reference.
- Data category.
- Scope.
- Requesting authority.
- Completion status.
- Exceptions.
- Completion timestamp.

Audit records should not unnecessarily reproduce the personal information that was deleted.

## 12. Testing

- Retention policy enforcement.
- Distributed deletion.
- Cache and index cleanup.
- Backup expiration.
- Legal hold handling.
- Restore-after-deletion scenarios.
- Partial failure recovery.
- Deletion verification.

## 13. Design Principles

- Retention is purpose-based.
- Deletion is a distributed workflow.
- Legal holds are explicit.
- Backups have separate lifecycle controls.
- Deletion completion is verified.
- Deletion failures remain visible.
