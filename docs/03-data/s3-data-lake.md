# S3 Data Lake

## 1. Purpose

Amazon S3 stores historical telemetry, flight records, replay inputs, analytics extracts, and selected immutable evidence artifacts. S3 is an object store, not a transactional mission database.

## 2. Data Layers

A logical layout may separate:
- **Raw:** original or minimally transformed source records.
- **Validated:** records passing schema and quality checks.
- **Curated:** normalized, deduplicated, privacy-filtered datasets.
- **Derived:** aggregates, anomaly outputs, and analytical features.
- **Replay:** controlled snapshots and event sequences used for testing or incident reconstruction.
- **Evidence:** immutable references or signed artifacts subject to stricter access controls.

These layers may be implemented as prefixes, buckets, or separately governed datasets.

## 3. Object Format and Partitioning

Prefer columnar formats such as Parquet for large analytical datasets where suitable. Preserve schema version, event-time semantics, source lineage, and partition metadata.

A candidate layout:

```text
s3://<bucket>/<environment>/<region>/<dataset>/
  date=YYYY-MM-DD/hour=HH/part-<object-id>.parquet
```

Partition granularity must be benchmarked. Too many small objects increase request and metadata overhead; overly large objects make selective replay expensive.

## 4. Durability and Integrity

For each finalized object or archive manifest, retain:
- Object key and version where enabled.
- Dataset and schema version.
- Time range and region.
- Record count and checksum.
- Source topic, partition, and offset ranges where applicable.
- Creation and verification timestamps.
- Retention and classification metadata.

Do not treat an upload attempt as a completed archive. Verify successful writes and manifest consistency before acknowledging archival completion.

## 5. Security

Use least-privilege IAM policies, encryption, controlled access points where appropriate, and separate permissions for writers, readers, replay jobs, and administrators. Avoid sensitive identifiers in object keys. Apply access logging and policy checks for export operations.

## 6. Lifecycle and Retention

Define lifecycle rules by dataset classification, regulatory obligations, customer agreements, and recovery needs. Lifecycle transitions to colder storage must account for retrieval latency and cost. Deletion must include relevant replicas, derived datasets, manifests, and indexes where policy requires it.

## 7. Replay Safety

Replay tooling must distinguish data reconstruction from command execution. Replayed events may rebuild state or support simulation, but cannot automatically cause a previously recorded physical command to be reissued. Physical actions require a new authorization and current safety evaluation.

## 8. Recovery

Use appropriate versioning, replication, backup, and object-lock controls for the applicable dataset. Test recovery of both the objects and the manifests/catalog required to discover and interpret them.

## 9. Monitoring

Track failed writes, incomplete multipart uploads, object count, average object size, archive lag, checksum failures, retrieval errors, lifecycle transition failures, and unexpected access.

## 10. Related Documents

- `historical-flight-data.md`
- `data-retention.md`
- `data-archival.md`
- `data-lifecycle.md`
- `backup-and-restore.md`