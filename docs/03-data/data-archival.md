# Data Archival

## 1. Purpose

Archival moves data from operationally optimized storage to a governed historical tier while preserving integrity, discoverability, and required evidence.

## 2. Archive Eligibility

Data becomes eligible according to its retention class, operational status, legal holds, customer requirements, and dependency checks. Active mission records and unresolved incident evidence must not be archived or deleted solely because they are old.

## 3. Archive Workflow

1. Select a bounded, eligible dataset or time range.
2. Capture a consistent source snapshot or a well-defined event range.
3. Serialize using a versioned format.
4. Write the object to S3.
5. Verify object existence, checksum, and expected record count.
6. Write or update the archive manifest.
7. Validate retrieval using a sample or configured verification process.
8. Mark the archive operation complete.
9. Expire the source only when policy allows and archival completeness is proven.

## 4. Idempotency

Each archive job has a stable job ID and source range. Retrying a failed job must not create ambiguous duplicate manifests or silently overwrite different data. Object keys should be deterministic or use immutable versioned identities.

## 5. Failure Handling

If an upload succeeds but manifest creation fails, a retry must discover and verify the existing object. If the manifest exists but the object is missing or corrupt, mark the archive incomplete and alert the owner. Do not expire the source until recovery completes.

## 6. Retrieval

Provide a catalog that resolves dataset, region, time range, schema version, and retention class to object references. Retrieval requests must be authorized, rate-limited, and logged.

## 7. Rehydration

Rehydrated data is a read or analytical input by default. It must not be merged into live mission state without a dedicated reconciliation workflow. Replay into a live command path is prohibited by default.

## 8. Observability

Track archive queue depth, source-to-archive lag, job duration, checksum failures, orphaned objects, missing manifests, retrieval success, and lifecycle transition failures.

## 9. Related Documents

- `s3-data-lake.md`
- `data-retention.md`
- `data-lifecycle.md`
- `backup-and-restore.md`