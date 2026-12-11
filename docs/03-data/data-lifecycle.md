# Data Lifecycle

## 1. Purpose

This document defines the lifecycle from data creation through active use, archival, retention expiration, and verified disposal.

## 2. Lifecycle Stages

1. **Capture:** receive data from an authorized producer.
2. **Validate:** authenticate, validate schema, check identity, and classify quality.
3. **Persist:** write to the owning durable store or configured event log.
4. **Project:** derive cache, search, and analytics representations.
5. **Use:** serve authorized operational, customer, safety, and analytical workflows.
6. **Archive:** package eligible history with manifest and integrity metadata.
7. **Retain:** preserve data under its assigned policy and any legal hold.
8. **Expire:** identify records and objects eligible for deletion.
9. **Dispose:** remove data from applicable stores, replicas, and derived representations.
10. **Verify:** record completion and investigate exceptions.

## 3. Lifecycle Metadata

Each dataset should define owner, classification, purpose, region, schema version, source lineage, retention class, deletion behavior, and legal-hold requirements.

## 4. Derived Data

Caches and search indexes must have documented rebuild and deletion behavior. Derived data must not silently outlive its lawful or contractual purpose. Aggregates can remain sensitive if they allow re-identification.

## 5. Failure Recovery

Lifecycle jobs are idempotent and resumable. A partial failure must leave a discoverable state such as `PENDING`, `IN_PROGRESS`, `VERIFICATION_FAILED`, or `COMPLETED`, with checkpoints and error details.

## 6. Data Integrity

Verify archive checksums and manifests before source expiration. Keep audit evidence of policy evaluation and disposal without retaining the very sensitive payload that policy required to be deleted.

## 7. Operational Metrics

Monitor records awaiting archival, age of oldest eligible data, lifecycle-job failure rate, deletion backlog, legal-hold exceptions, orphaned objects, and verification failures.

## 8. Related Documents

- `data-retention.md`
- `data-archival.md`
- `s3-data-lake.md`
- `backup-and-restore.md`